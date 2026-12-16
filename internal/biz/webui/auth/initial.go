package auth

// Initial admin credentials, used only when the user table is empty.
const (
	InitialAdminUsername = "admin"
	InitialAdminPassword = "admin123"
)

func (s *Service) EnsureInitialAdmin() (bool, error) {
	return s.BootstrapAdmin(InitialAdminUsername, InitialAdminPassword)
}
