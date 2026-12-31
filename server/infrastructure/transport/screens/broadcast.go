package screens

import (
	"context"

	screensv1 "github.com/DaanV2/mechanus/server/proto/screens/v1"
	"google.golang.org/protobuf/proto"
)

// broadcastByViewer queues messages for all listeners of this screen, where GMs get other messages than everyone else,
// as fog of war only hides from the latter. build is called once per kind of listener present.
func (s *ScreenHandler) broadcastByViewer(ctx context.Context, build func(gm bool) []*screensv1.ServerMessage) {
	encoded := map[bool][]byte{}
	for _, listener := range s.listeners.Items() {
		gm := listener.info.IsGM()
		data, ok := encoded[gm]
		if !ok {
			if msgs := build(gm); len(msgs) > 0 {
				var err error
				if data, err = proto.Marshal(&screensv1.ServerMessages{Action: msgs}); err != nil {
					s.logger.From(ctx).Error("could not marshal broadcast", "error", err)

					return
				}
			}
			encoded[gm] = data
		}
		if data != nil {
			// Only fails for a closed connection, which is removed once its read loop ends
			_ = listener.enqueue(ctx, data)
		}
	}
}
