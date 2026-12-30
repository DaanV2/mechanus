# Campaign journal

Every campaign has a journal for quests, clues and handouts. Open it with **Open journal** on the campaign page. It works
on a phone.

## Entries

An entry has a title, plain text and optionally an image. Images come from the shared assets: upload them in the asset
browser (**Manage assets** in the GM view) first.

Only GMs (the `gm` role or higher) write, hide and delete entries. Owning a campaign is not enough. An entry is visible to
the campaign's members unless it is **hidden**; tick the box while creating it to prepare it out of sight. A hidden entry,
its image address and its notes are not sent to anyone but GMs. Deleting an entry also deletes its notes.

The image file itself is served like every asset: whoever knows its address can load it, hidden entry or not.

## Notes

Members of the campaign write notes under the entries they can see. A note is **private** (the author and GMs) unless its
author ticks **Share with the party**. Only the author can change a note; the author and GMs can delete it.

An open page follows what others change: an entry the GM reveals shows up without reloading, and one that is hidden goes away.

## Journals page

**Journals** in the menu lists what can be read per campaign: the campaign journal and a journal per character. A
character's journal holds the notes its player wrote under the campaign's entries. The player can add a note there to one
of the listed entries; a first note on another entry is written in the campaign journal, and nobody else adds notes on a
character's journal. An existing note can be changed or deleted in either place, by whoever may do so. Two characters of the
same player have the same journal.

A character's journal can also be opened with **Open journal** on its page under **Characters**.

You only see the notes you may see anyway, and a character without any of those is not listed.

## Info board

A screen with the `infoboard` view shows the titles of the entries that are not hidden, of the campaign that is being played
(picked in the GM view), and one **handout**: an entry with its
text and image. Notes are never on it. It follows the journal right away.

While such a scene is active, a GM picks the handout with **Show on info board** and removes it with **Clear info board**.
The pick lasts until the variant is switched. A scene file can name the handout to start with.

A handout that doesn't fit can be scrolled by dragging it or with the mouse wheel, by logged in users and on paired
touch screens (unless their [touch mode](configuration/scene-files.md#touch-screens) is `none` or they are locked). Each
screen scrolls on its own. Other screens cut the text off. The board also leaves out the oldest titles when there are
more than fit.
