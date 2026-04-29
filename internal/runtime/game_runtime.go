package runtime

import "context"

type GameRuntime struct {
	TickLoop        *TickLoop
	Saver           *Saver
	ResourceRespawn *ResourceRespawnLoop
	GatherComplete  *GatherCompleteLoop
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
	if r.GatherComplete != nil {
		go r.GatherComplete.Run(ctx)
	}
}
