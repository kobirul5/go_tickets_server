package event

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}
