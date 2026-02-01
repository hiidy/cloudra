package cloudra

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/biz"
	"github.com/hiidy/cloudra/internal/cloudra/handler/http"
	"github.com/hiidy/cloudra/internal/cloudra/model"
	"github.com/hiidy/cloudra/internal/cloudra/store"
	"github.com/hiidy/cloudra/internal/pkg/log"
	ginmw "github.com/hiidy/cloudra/internal/pkg/middleware/gin"
	"github.com/hiidy/cloudra/pkg/auth"
	"github.com/hiidy/cloudra/storage"
	"github.com/hiidy/cloudra/storage/local"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Server holds all server dependencies.
type Server struct {
	cfg    *Config
	db     *gorm.DB
	engine *gin.Engine
}

// NewServer creates and configures a new server.
func NewServer(cfg *Config) (*Server, error) {
	// Initialize database
	db, err := initDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("init database: %w", err)
	}

	// Initialize storage
	storageDriver, err := initStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("init storage: %w", err)
	}

	// Create auth manager
	authManager := auth.NewManager(auth.Config{
		JWTSecret:          cfg.JWT.Secret,
		SiteID:             cfg.JWT.SiteID,
		AccessTokenExpire:  cfg.JWT.AccessTokenExpire,
		RefreshTokenExpire: cfg.JWT.RefreshTokenExpire,
	})

	// Create store factory
	storeFactory := store.NewStore(db)

	// Create business logic layer
	bizLayer := biz.NewBiz(storeFactory, authManager, storageDriver)

	// Create HTTP handler
	handler := http.NewHandler(bizLayer)

	// Create auth middleware
	authMiddleware := ginmw.NewAuthMiddleware(storeFactory, authManager)

	// Setup Gin engine
	gin.SetMode(cfg.Server.Mode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(ginmw.Logger())
	engine.Use(ginmw.CORS(ginmw.CORSConfig{
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		AllowedMethods: cfg.CORS.AllowedMethods,
		AllowedHeaders: cfg.CORS.AllowedHeaders,
	}))

	// Register routes
	handler.RegisterRoutes(engine, authMiddleware)

	return &Server{
		cfg:    cfg,
		db:     db,
		engine: engine,
	}, nil
}

// Run starts the server.
func (s *Server) Run() error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port)
	log.Info("server starting", log.String("addr", addr))
	return s.engine.Run(addr)
}

// initDB initializes the database connection.
func initDB(cfg *Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	switch cfg.Database.Type {
	case "sqlite":
		dialector = sqlite.Open(cfg.Database.SQLitePath)
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.Name,
		)
		dialector = mysql.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Database.Type)
	}

	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&model.User{}, &model.File{}, &model.Entity{}); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return db, nil
}

// initStorage initializes the storage driver.
func initStorage(cfg *Config) (storage.Driver, error) {
	switch cfg.Storage.Type {
	case "local":
		return local.NewDriverWithPath(cfg.Storage.Local.Path)
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", cfg.Storage.Type)
	}
}
