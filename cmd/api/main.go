package main

import (
	"Social/internal/auth"
	"Social/internal/db"
	"Social/internal/env"
	"Social/internal/mailer"
	ratelimiter "Social/internal/rateLimiter"
	"Social/internal/store"
	"Social/internal/store/cache"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const version = "1.4.0"

//	@title			Social API
//	@description	Api for Social Networking.
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath					/v1
// @securityDefinitions.apikey	ApiKeyAuth
//
// @in							header
// @name						Authorization
// @description
func main() {

	cfg := config{
		addr:        env.GetString("ADDR", ":8080"),
		apiURL:      env.GetString("EXTERNAL_URL", "localhost:8080"),
		frontendURL: env.GetString("FRONT_END_URL", "http://localhost:5173"),
		db: dbConfig{
			addr:               env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/social?sslmode=disable"),
			maxOpenConnections: env.GetInt("DB_MAX_OPEN_CONNECTIONS", 2),
			maxIdleConnections: env.GetInt("DB_MAX_IDLE_CONNECTIONS", 2),
			maxIdleTime:        env.GetString("DB_IDLE_TIME", "2m"),
		},
		redisCfg: redisConfig{
			addr:    env.GetString("REDIS_ADDR", ""),
			pw:      env.GetString("REDIS_PW", ""),
			db:      env.GetInt("REDIS_DB", 0),
			enabled: env.GetBool("REDIS_ENABLED", false),
		},
		env: env.GetString("ENV", "devlopment"),

		mail: mailConfig{
			exp:       time.Hour * 24, //1 Day To accept the Invite
			fromEmail: env.GetString("FROM_EMAIL", ""),
			mailtrap: mailtrapConfig{
				MailHostName: env.GetString("MAIL_HOST_NAME", ""),
				MailUsername: env.GetString("MAIL_USER_NAME", ""),
				MailPassword: env.GetString("MAIL_PASSWORD", " "),
				apiKey:       env.GetString("MAILTRAP_API_KEY", ""),
			},
			// ResendMailer: ResendMailerConfig{
			// 	apiKey: env.GetString("RESEND_API_KEY", ""),
			// },
		},
		auth: authConfig{
			basic: basicConfig{
				username: env.GetString("AUTH_USERNAME", "example"),
				password: env.GetString("AUTH_PASSWORD", "example"),
			},
			token: tokenConfig{
				secret: env.GetString("JWT_SECRET_KEY", "example"),
				exp:    time.Hour * 24, //1 Day
				iss:    "Social",
				aud:    "Social",
			},
		},
		ratelimiter: ratelimiter.Config{
			RequestsPerTimeFrame: env.GetInt("REQUESR_PER_TIME_FRAME", 20),
			TimeFrame:            time.Second * 5,
			Enabled:              env.GetBool("RATE_LIMITER_ENABLED", true),
		},
	}

	//logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	//databae
	db, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConnections,
		cfg.db.maxIdleConnections,
		cfg.db.maxIdleTime,
	)

	if err != nil {
		logger.Panic(err)
	}
	defer db.Close()
	logger.Info("databse Pool established")

	store := store.NewPostgresStorage(db)
	//Redis
	var redisDB *redis.Client
	if cfg.redisCfg.enabled {
		redisDB = cache.NewRedisClient(cfg.redisCfg.addr, cfg.redisCfg.pw, cfg.redisCfg.db)
		logger.Info("Redis cache Connection is Established")
	}

	cacheStore := cache.NewRedisStorage(redisDB)

	mailtrap, err := mailer.NewMailTrapClient(cfg.mail.fromEmail, cfg.mail.mailtrap.MailHostName, cfg.mail.mailtrap.MailUsername, cfg.mail.mailtrap.MailPassword, cfg.mail.mailtrap.apiKey)
	if err != nil {
		logger.Fatal(err)
	}
	// mailer := mailer.NewResend(cfg.mail.ResendMailer.apiKey, cfg.mail.fromEmail)

	jwtAuthenticator := auth.NewJWTAuthenticator(cfg.auth.token.secret, cfg.auth.token.iss, cfg.auth.token.aud, cfg.auth.token.exp)

	//RateLimiter
	rateLimit := ratelimiter.NewFixedWindowLimiter(cfg.ratelimiter.RequestsPerTimeFrame, cfg.ratelimiter.TimeFrame)

	app := &application{
		config:        cfg,
		store:         store,
		cacheStorage:  cacheStore,
		logger:        logger,
		mailer:        mailtrap,
		authenticator: jwtAuthenticator,
		rateLimiter:   rateLimit,
	}

	mux := app.mount()

	logger.Fatal(app.run(mux))
}
