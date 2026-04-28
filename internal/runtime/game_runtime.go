package runtime

import "context"

type GameRuntime struct {
	TickLoop        *TickLoop
	Saver           *Saver
	ResourceRespawn *ResourceRespawnLoop
}

func (r *GameRuntime) Run(ctx context.Context) {
	if r.TickLoop != nil {
		go r.TickLoop.Run(ctx)
	}
	if r.Saver != nil {
		go r.Saver.Run(ctx)
	}
	if r.ResourceRespawn != nil {
		go r.ResourceRespawn.Run(ctx)
	}
}
