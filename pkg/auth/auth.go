package auth

// Manager defines the interface for authentication operations.
type Manager interface {
	HashPassword(password string) (string, error)
	VerifyPassword(password, hashedPassword string) bool
	ValidatePassword(password string) error
	GenerateTokenPair(userID uint, email, password string) (*TokenPair, error)
	ParseToken(tokenString string) (*Claims, error)
	ValidateStateHash(claims *Claims, password string) bool
	// NeedsMigration returns true if the password is in legacy (SHA256) format.
	NeedsMigration(hashedPassword string) bool
}

// manager is the concrete implementation of Manager.
type manager struct {
	jwtSecret       string
	siteID          string
	accessExpire    int
	refreshExpire   int
}

// Config holds auth manager configuration.
type Config struct {
	JWTSecret           string
	SiteID              string
	AccessTokenExpire   int
	RefreshTokenExpire  int
}

// NewManager creates a new auth manager.
func NewManager(cfg Config) Manager {
	return &manager{
		jwtSecret:     cfg.JWTSecret,
		siteID:        cfg.SiteID,
		accessExpire:  cfg.AccessTokenExpire,
		refreshExpire: cfg.RefreshTokenExpire,
	}
}

func (m *manager) HashPassword(password string) (string, error) {
	return hashPasswordBcrypt(password)
}

func (m *manager) VerifyPassword(password, hashedPassword string) bool {
	return verifyPassword(password, hashedPassword)
}

func (m *manager) ValidatePassword(password string) error {
	return validatePassword(password)
}

func (m *manager) GenerateTokenPair(userID uint, email, password string) (*TokenPair, error) {
	stateHash := generateStateHash(email, password, m.siteID)

	accessToken, err := generateToken(userID, email, stateHash, AccessToken, m.accessExpire, m.jwtSecret, m.siteID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := generateToken(userID, email, stateHash, RefreshToken, m.refreshExpire, m.jwtSecret, m.siteID)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(m.accessExpire * 60),
	}, nil
}

func (m *manager) ParseToken(tokenString string) (*Claims, error) {
	return parseToken(tokenString, m.jwtSecret)
}

func (m *manager) ValidateStateHash(claims *Claims, password string) bool {
	expectedHash := generateStateHash(claims.Email, password, m.siteID)
	return claims.StateHash == expectedHash
}

func (m *manager) NeedsMigration(hashedPassword string) bool {
	return needsMigration(hashedPassword)
}
