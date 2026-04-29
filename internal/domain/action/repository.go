package action

type Store interface {
	Start(a Action) bool
	Get(playerID string) (Action, bool)
	Clear(playerID string)
	List() []Action
}
