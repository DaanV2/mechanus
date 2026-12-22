package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect"
	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/engine/resources"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xerrors"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	"github.com/DaanV2/mechanus/server/proto/campaigns/v1/campaignsv1connect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ campaignsv1connect.JournalServiceHandler = &JournalServiceHandler{}

const (
	JournalLogger logging.Prefixed = "grpc-journal"

	maxJournalTitle = 200    // Characters
	maxJournalText  = 20_000 // Characters
	maxJournalNote  = 5_000  // Characters
)

var (
	// ErrInvalidJournalTitle is returned when an entry has no title, or a too long one.
	ErrInvalidJournalTitle = errors.New("the title cannot be empty or longer than 200 characters")
	// ErrInvalidJournalText is returned when the text of an entry is too long.
	ErrInvalidJournalText = errors.New("the text cannot be longer than 20000 characters")
	// ErrInvalidJournalNote is returned when a note has no text, or too much of it.
	ErrInvalidJournalNote = errors.New("a note cannot be empty or longer than 5000 characters")
	// ErrInvalidJournalImage is returned when the image of an entry is not a shared image asset.
	ErrInvalidJournalImage = errors.New("the image has to be an existing shared image asset")
	// ErrNotNoteAuthor is returned when someone else than its author changes a note.
	ErrNotNoteAuthor = errors.New("only the author of the note can do this")
)

// AssetReferences turns an asset reference into where it can be loaded from.
type AssetReferences interface {
	Resolve(sceneID, ref string) (*assets.Resolved, error)
}

// JournalServiceHandler implements the journal gRPC service. What a caller may see:
// GMs everything, members of the campaign the entries that aren't hidden with the shared notes and their own.
type JournalServiceHandler struct {
	journal *application.JournalService
	// campaigns decides who can see a campaign
	campaigns *CampaignServiceHandler
	assets    AssetReferences
}

// NewJournalServiceHandler creates a new JournalServiceHandler.
func NewJournalServiceHandler(journal *application.JournalService, campaigns *CampaignServiceHandler, assetReferences AssetReferences) *JournalServiceHandler {
	return &JournalServiceHandler{journal: journal, campaigns: campaigns, assets: assetReferences}
}

// List implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) List(ctx context.Context, req *connect.Request[campaignsv1.ListJournalRequest]) (*connect.Response[campaignsv1.ListJournalResponse], error) {
	jwt, err := requireRole(ctx, roles.Viewer)
	if err != nil {
		return nil, err
	}
	campaign, err := h.campaigns.visibleCampaign(ctx, jwt, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	return h.list(ctx, jwt, campaign.ID)
}

// list returns what the caller may see of the journal, the caller has done the campaign check.
func (h *JournalServiceHandler) list(ctx context.Context, jwt authentication.JWTContext, campaignID string) (*connect.Response[campaignsv1.ListJournalResponse], error) {
	journal, err := h.journal.Get(ctx, campaignID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("reading the journal of campaign %q: %w", campaignID, err))
	}

	result := make([]*campaignsv1.JournalEntry, 0, len(journal.Entries))
	for _, entry := range journal.Entries {
		if entry.Hidden && !jwt.IsAuthenicatedWithRole(roles.GM) {
			continue
		}
		result = append(result, h.toEntry(ctx, jwt, entry, journal.Notes[entry.ID], journal.Authors))
	}

	return connect.NewResponse(&campaignsv1.ListJournalResponse{Entries: result}), nil
}

// CreateEntry implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) CreateEntry(ctx context.Context, req *connect.Request[campaignsv1.CreateJournalEntryRequest]) (*connect.Response[campaignsv1.CreateJournalEntryResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}
	title, err := entryContent(req.Msg.GetTitle(), req.Msg.GetText())
	if err != nil {
		return nil, err
	}
	if err := h.checkImage(req.Msg.GetImage()); err != nil {
		return nil, err
	}
	campaign, err := h.campaigns.visibleCampaign(ctx, jwt, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	return h.createEntry(ctx, jwt, &models.JournalEntry{
		CampaignID: campaign.ID,
		Title:      title,
		Text:       req.Msg.GetText(),
		Image:      req.Msg.GetImage(),
		Hidden:     req.Msg.GetHidden(),
	})
}

// createEntry stores the entry, the caller has done the checks.
func (h *JournalServiceHandler) createEntry(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry) (*connect.Response[campaignsv1.CreateJournalEntryResponse], error) {
	if err := h.journal.CreateEntry(ctx, entry); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("creating an entry in campaign %q: %w", entry.CampaignID, err))
	}
	JournalLogger.From(ctx).Info("journal entry created",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID, "hidden", entry.Hidden)

	return connect.NewResponse(&campaignsv1.CreateJournalEntryResponse{Entry: h.toEntry(ctx, jwt, entry, nil, nil)}), nil
}

// UpdateEntry implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) UpdateEntry(ctx context.Context, req *connect.Request[campaignsv1.UpdateJournalEntryRequest]) (*connect.Response[campaignsv1.UpdateJournalEntryResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}
	title, err := entryContent(req.Msg.GetTitle(), req.Msg.GetText())
	if err != nil {
		return nil, err
	}
	entry, err := h.visibleEntry(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	// An image that was removed from the assets stays on its entry, and doesn't block editing the rest
	if req.Msg.GetImage() != entry.Image {
		if err := h.checkImage(req.Msg.GetImage()); err != nil {
			return nil, err
		}
	}
	entry.Title, entry.Text, entry.Image = title, req.Msg.GetText(), req.Msg.GetImage()

	return h.updateEntry(ctx, jwt, entry)
}

// updateEntry saves the entry, the caller has done the checks.
func (h *JournalServiceHandler) updateEntry(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry) (*connect.Response[campaignsv1.UpdateJournalEntryResponse], error) {
	if err := h.journal.UpdateEntry(ctx, entry); err != nil {
		return nil, journalError("updating entry", entry.ID, err)
	}
	JournalLogger.From(ctx).Info("journal entry updated",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID)

	result, err := h.entryWithNotes(ctx, jwt, entry)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.UpdateJournalEntryResponse{Entry: result}), nil
}

// SetEntryHidden implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) SetEntryHidden(ctx context.Context, req *connect.Request[campaignsv1.SetJournalEntryHiddenRequest]) (*connect.Response[campaignsv1.SetJournalEntryHiddenResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}
	entry, err := h.visibleEntry(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return h.setEntryHidden(ctx, jwt, entry, req.Msg.GetHidden())
}

// setEntryHidden hides or unhides the entry, the caller has done the checks.
func (h *JournalServiceHandler) setEntryHidden(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry, hidden bool) (*connect.Response[campaignsv1.SetJournalEntryHiddenResponse], error) {
	if err := h.journal.SetEntryHidden(ctx, entry, hidden); err != nil {
		return nil, journalError("hiding entry", entry.ID, err)
	}
	entry.Hidden = hidden
	what := "journal entry unhidden"
	if hidden {
		what = "journal entry hidden"
	}
	JournalLogger.From(ctx).Info(what, "userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID)

	result, err := h.entryWithNotes(ctx, jwt, entry)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.SetJournalEntryHiddenResponse{Entry: result}), nil
}

// DeleteEntry implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) DeleteEntry(ctx context.Context, req *connect.Request[campaignsv1.DeleteJournalEntryRequest]) (*connect.Response[campaignsv1.DeleteJournalEntryResponse], error) {
	jwt, err := requireRole(ctx, roles.GM)
	if err != nil {
		return nil, err
	}
	entry, err := h.visibleEntry(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}

	return h.deleteEntry(ctx, jwt, entry)
}

// deleteEntry removes the entry, the caller has done the checks.
func (h *JournalServiceHandler) deleteEntry(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry) (*connect.Response[campaignsv1.DeleteJournalEntryResponse], error) {
	if err := h.journal.DeleteEntry(ctx, entry); err != nil {
		return nil, journalError("deleting entry", entry.ID, err)
	}
	JournalLogger.From(ctx).Info("journal entry deleted",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID)

	return connect.NewResponse(&campaignsv1.DeleteJournalEntryResponse{}), nil
}

// CreateNote implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) CreateNote(ctx context.Context, req *connect.Request[campaignsv1.CreateJournalNoteRequest]) (*connect.Response[campaignsv1.CreateJournalNoteResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}
	text, err := noteText(req.Msg.GetText())
	if err != nil {
		return nil, err
	}
	entry, err := h.visibleEntry(ctx, jwt, req.Msg.GetEntryId())
	if err != nil {
		return nil, err
	}

	return h.createNote(ctx, jwt, entry, &models.JournalNote{
		EntryID:  entry.ID,
		AuthorID: jwt.Claims.User.ID,
		Text:     text,
		Shared:   req.Msg.GetShared(),
	})
}

// createNote stores the note, the caller has done the checks.
func (h *JournalServiceHandler) createNote(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry, note *models.JournalNote) (*connect.Response[campaignsv1.CreateJournalNoteResponse], error) {
	if err := h.journal.CreateNote(ctx, note); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("creating a note on entry %q: %w", entry.ID, err))
	}
	JournalLogger.From(ctx).Info("journal note created",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID, "noteId", note.ID)

	result, err := h.noteWithAuthor(ctx, jwt, note)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.CreateJournalNoteResponse{Note: result}), nil
}

// UpdateNote implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) UpdateNote(ctx context.Context, req *connect.Request[campaignsv1.UpdateJournalNoteRequest]) (*connect.Response[campaignsv1.UpdateJournalNoteResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}
	text, err := noteText(req.Msg.GetText())
	if err != nil {
		return nil, err
	}
	entry, note, err := h.visibleNote(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	if !isAuthor(jwt, note) {
		return nil, connect.NewError(connect.CodePermissionDenied, ErrNotNoteAuthor)
	}
	note.Text, note.Shared = text, req.Msg.GetShared()

	return h.updateNote(ctx, jwt, entry, note)
}

// updateNote saves the note, the caller has done the checks.
func (h *JournalServiceHandler) updateNote(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry, note *models.JournalNote) (*connect.Response[campaignsv1.UpdateJournalNoteResponse], error) {
	if err := h.journal.UpdateNote(ctx, note); err != nil {
		return nil, journalError("updating note", note.ID, err)
	}
	JournalLogger.From(ctx).Info("journal note updated",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID, "noteId", note.ID)

	result, err := h.noteWithAuthor(ctx, jwt, note)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&campaignsv1.UpdateJournalNoteResponse{Note: result}), nil
}

// DeleteNote implements campaignsv1connect.JournalServiceHandler.
func (h *JournalServiceHandler) DeleteNote(ctx context.Context, req *connect.Request[campaignsv1.DeleteJournalNoteRequest]) (*connect.Response[campaignsv1.DeleteJournalNoteResponse], error) {
	jwt, err := requireRole(ctx, roles.User)
	if err != nil {
		return nil, err
	}
	entry, note, err := h.visibleNote(ctx, jwt, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	if !canDeleteNote(jwt, note) {
		return nil, connect.NewError(connect.CodePermissionDenied, ErrNotNoteAuthor)
	}

	return h.deleteNote(ctx, jwt, entry, note)
}

// deleteNote removes the note, the caller has done the checks.
func (h *JournalServiceHandler) deleteNote(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry, note *models.JournalNote) (*connect.Response[campaignsv1.DeleteJournalNoteResponse], error) {
	if err := h.journal.DeleteNote(ctx, note.ID); err != nil {
		return nil, journalError("deleting note", note.ID, err)
	}
	JournalLogger.From(ctx).Info("journal note deleted",
		"userId", jwt.Claims.User.ID, "campaignId", entry.CampaignID, "entryId", entry.ID, "noteId", note.ID)

	return connect.NewResponse(&campaignsv1.DeleteJournalNoteResponse{}), nil
}

// visibleEntry looks up an entry the caller may see. Anything else answers not found, so ids can't be probed.
func (h *JournalServiceHandler) visibleEntry(ctx context.Context, jwt authentication.JWTContext, id string) (*models.JournalEntry, error) {
	if id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}
	entry, err := h.journal.Entry(ctx, id)
	if err != nil {
		return nil, journalError("retrieving entry", id, err)
	}
	if _, err := h.campaigns.visibleCampaign(ctx, jwt, entry.CampaignID); err != nil {
		return nil, err
	}
	if entry.Hidden && !jwt.IsAuthenicatedWithRole(roles.GM) {
		return nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	}

	return entry, nil
}

// visibleNote looks up a note the caller may see, with its entry.
func (h *JournalServiceHandler) visibleNote(ctx context.Context, jwt authentication.JWTContext, id string) (*models.JournalEntry, *models.JournalNote, error) {
	if id == "" {
		return nil, nil, connect.NewError(connect.CodeInvalidArgument, xerrors.ErrNotExist)
	}
	note, err := h.journal.Note(ctx, id)
	if err != nil {
		return nil, nil, journalError("retrieving note", id, err)
	}
	entry, err := h.visibleEntry(ctx, jwt, note.EntryID)
	if err != nil {
		return nil, nil, err
	}
	if !canSeeNote(jwt, note) {
		return nil, nil, connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	}

	return entry, note, nil
}

// checkImage accepts no image, or an existing shared image. Other references would let an entry point anywhere.
func (h *JournalServiceHandler) checkImage(ref string) error {
	if ref == "" {
		return nil
	}
	if !strings.HasPrefix(ref, resources.SharedAssetPrefix) {
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidJournalImage)
	}
	resolved, err := h.assets.Resolve("", ref)
	if err != nil || !strings.HasPrefix(resolved.MediaType, "image/") {
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidJournalImage)
	}

	return nil
}

func (h *JournalServiceHandler) entryWithNotes(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry) (*campaignsv1.JournalEntry, error) {
	notes, err := h.journal.Notes(ctx, entry.ID)
	if err != nil {
		return nil, journalError("listing the notes of entry", entry.ID, err)
	}
	ids := make([]string, 0, len(notes))
	for _, n := range notes {
		ids = append(ids, n.AuthorID)
	}
	authors, err := h.journal.AuthorNames(ctx, ids)
	if err != nil {
		return nil, journalError("looking up the authors of entry", entry.ID, err)
	}

	return h.toEntry(ctx, jwt, entry, notes, authors), nil
}

func (h *JournalServiceHandler) noteWithAuthor(ctx context.Context, jwt authentication.JWTContext, note *models.JournalNote) (*campaignsv1.JournalNote, error) {
	authors, err := h.journal.AuthorNames(ctx, []string{note.AuthorID})
	if err != nil {
		return nil, journalError("looking up the author of note", note.ID, err)
	}

	return toNote(jwt, note, authors), nil
}

// toEntry converts an entry the caller may see, leaving out the notes they may not.
func (h *JournalServiceHandler) toEntry(ctx context.Context, jwt authentication.JWTContext, entry *models.JournalEntry, notes []*models.JournalNote, authors map[string]string) *campaignsv1.JournalEntry {
	result := &campaignsv1.JournalEntry{
		Id:         entry.ID,
		CampaignId: entry.CampaignID,
		Title:      entry.Title,
		Text:       entry.Text,
		Image:      entry.Image,
		Hidden:     entry.Hidden,
		CreatedAt:  timestamppb.New(entry.CreatedAt),
	}
	if entry.Image != "" {
		resolved, err := h.assets.Resolve("", entry.Image)
		if err != nil {
			// The asset was renamed or deleted, the rest of the entry is still worth showing
			JournalLogger.From(ctx).Debug("journal image not available", "entryId", entry.ID, "error", err)
		} else {
			result.ImageUrl = resolved.URL
		}
	}
	for _, note := range notes {
		if canSeeNote(jwt, note) {
			result.Notes = append(result.Notes, toNote(jwt, note, authors))
		}
	}

	return result
}

func toNote(jwt authentication.JWTContext, note *models.JournalNote, authors map[string]string) *campaignsv1.JournalNote {
	return &campaignsv1.JournalNote{
		Id:         note.ID,
		EntryId:    note.EntryID,
		AuthorId:   note.AuthorID,
		AuthorName: authors[note.AuthorID],
		Text:       note.Text,
		Shared:     note.Shared,
		CanEdit:    isAuthor(jwt, note),
		CanDelete:  canDeleteNote(jwt, note),
		CreatedAt:  timestamppb.New(note.CreatedAt),
	}
}

func isAuthor(jwt authentication.JWTContext, note *models.JournalNote) bool {
	return note.AuthorID == jwt.Claims.User.ID
}

func canSeeNote(jwt authentication.JWTContext, note *models.JournalNote) bool {
	return note.Shared || isAuthor(jwt, note) || jwt.IsAuthenicatedWithRole(roles.GM)
}

func canDeleteNote(jwt authentication.JWTContext, note *models.JournalNote) bool {
	return isAuthor(jwt, note) || jwt.IsAuthenicatedWithRole(roles.GM)
}

// entryContent checks the title and text of an entry, and returns the title without surrounding spaces.
func entryContent(title, text string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > maxJournalTitle {
		return "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidJournalTitle)
	}
	if utf8.RuneCountInString(text) > maxJournalText {
		return "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidJournalText)
	}

	return title, nil
}

func noteText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxJournalNote {
		return "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidJournalNote)
	}

	return text, nil
}

// journalError answers not found for what isn't there, anything else is an internal error.
func journalError(what, id string, err error) error {
	if persistence.IsNotExist(err) {
		return connect.NewError(connect.CodeNotFound, xerrors.ErrNotExist)
	}

	return connect.NewError(connect.CodeInternal, fmt.Errorf("%s %q: %w", what, id, err))
}
