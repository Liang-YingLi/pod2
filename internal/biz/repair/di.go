package repair

type Service struct {
	agvTransitionRepo AgvTransitionRepo
}

func NewService(agvTransitionRepo AgvTransitionRepo) *Service {
	return &Service{
		agvTransitionRepo: agvTransitionRepo,
	}
}
