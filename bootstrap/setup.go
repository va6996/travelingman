package bootstrap

import (
	"context"
	"fmt"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/firebase/genkit/go/plugins/ollama"
	"github.com/sirupsen/logrus"
	agents_v2 "github.com/va6996/travelingman/agents/v2"
	zaiconfig "github.com/va6996/travelingman/bootstrap/zai"
	"github.com/va6996/travelingman/config"
	"github.com/va6996/travelingman/log"
	orm_v1 "github.com/va6996/travelingman/orm"
	orm_v2 "github.com/va6996/travelingman/orm/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"github.com/va6996/travelingman/plugins/core"
	"github.com/va6996/travelingman/plugins/nager"
	"github.com/va6996/travelingman/plugins/tavily"
	"github.com/va6996/travelingman/tools"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type App struct {
	Genkit        *genkit.Genkit
	Registry      *tools.Registry
	Model         ai.Model
	AmadeusClient *amadeus.Client
	NagerClient   *nager.Client
	IntentAgent   *agents_v2.IntentAgent
	DB            *gorm.DB
}

func Setup(ctx context.Context, cfg *config.Config) (*App, error) {
	level, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)
	log.Infof(ctx, "Log level set to: %s", level)

	var gk *genkit.Genkit
	var model ai.Model

	if cfg.AI.Plugin == "ollama" {
		log.Infof(ctx, "Using Ollama Plugin (Model: %s)...", cfg.AI.Ollama.Model)
		ollamaPlugin := &ollama.Ollama{
			ServerAddress: cfg.AI.Ollama.BaseURL,
		}
		gk = genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

		model = ollamaPlugin.DefineModel(gk, ollama.ModelDefinition{
			Name: cfg.AI.Ollama.Model,
			Type: "chat",
		}, &ai.ModelOptions{
			Supports: &ai.ModelSupports{
				Multiturn:  true,
				SystemRole: true,
				Tools:      true,
				Media:      false,
			},
		})
	} else if cfg.AI.Plugin == "zai" {
		log.Infof(ctx, "Using Z.ai Plugin (Model: %s)...", cfg.AI.Zai.Model)
		if cfg.AI.Zai.APIKey == "" {
			return nil, fmt.Errorf("ZAI_API_KEY must be set (or set AI_PLUGIN=gemini or ollama)")
		}

		zaiPlugin := &zaiconfig.Zai{
			APIKey:  cfg.AI.Zai.APIKey,
			BaseURL: "https://api.z.ai/api/coding/paas/v4/",
		}
		gk = genkit.Init(ctx, genkit.WithPlugins(zaiPlugin))
		model = zaiPlugin.Model(gk, cfg.AI.Zai.Model)
	} else {
		log.Info(context.Background(), "Using Gemini Plugin...")
		if cfg.AI.Gemini.APIKey == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY must be set (or set AI_PLUGIN=ollama or zai)")
		}

		gk = genkit.Init(ctx, genkit.WithPlugins(&googlegenai.GoogleAI{
			APIKey: cfg.AI.Gemini.APIKey,
		}))
		model = googlegenai.GoogleAIModel(gk, cfg.AI.Gemini.Model)
	}

	dbFile := "travelingman.db"
	log.Infof(ctx, "Connecting to SQLite database at %s...", dbFile)
	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
		log.Warnf(ctx, "Failed to set WAL mode: %v", err)
	}

	if err := db.AutoMigrate(
		&orm_v1.APICache{},
		&orm_v2.Session{},
		&orm_v2.SessionUser{},
		&orm_v2.ItineraryVersion{},
		&orm_v2.UserLastSeen{},
		&orm_v2.BlockLock{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database schema: %w", err)
	}

	registry := tools.NewRegistry()

	core.NewClient(gk, registry)

	nagerClient := nager.NewClient(gk, registry)

	if cfg.Amadeus.ClientID == "" || cfg.Amadeus.ClientSecret == "" {
		return nil, fmt.Errorf("AMADEUS_CLIENT_ID and AMADEUS_CLIENT_SECRET must be set")
	}

	isProd := strings.ToLower(cfg.Amadeus.Environment) == "production"
	if isProd {
		log.Infof(ctx, "Using Amadeus PRODUCTION Environment")
	} else {
		log.Infof(ctx, "Using Amadeus TEST Environment")
	}

	amadeusConfig := amadeus.Config{
		ClientID:     cfg.Amadeus.ClientID,
		ClientSecret: cfg.Amadeus.ClientSecret,
		IsProduction: isProd,
		FlightLimit:  cfg.Amadeus.Limit.Flight,
		HotelLimit:   cfg.Amadeus.Limit.Hotel,
		Timeout:      cfg.Amadeus.Timeout,
		CacheTTL: amadeus.CacheTTLConfig{
			Location: cfg.Amadeus.CacheTTL.Location,
			Flight:   cfg.Amadeus.CacheTTL.Flight,
			Hotel:    cfg.Amadeus.CacheTTL.Hotel,
		},
	}

	amadeusClient, err := amadeus.NewClient(
		amadeusConfig,
		gk,
		registry,
		db,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Amadeus client: %w", err)
	}

	if cfg.Tavily.APIKey != "" {
		log.Info(context.Background(), "Initializing Tavily client...")
		tavily.NewClient(cfg.Tavily.APIKey, gk, registry, cfg.Tavily.Timeout)
	} else {
		log.Info(ctx, "Tavily API key not provided, Tavily tools will not be available")
	}

	intentAgent := agents_v2.NewIntentAgent(gk, model, amadeusClient, nagerClient, registry)

	return &App{
		Genkit:        gk,
		Registry:      registry,
		Model:         model,
		AmadeusClient: amadeusClient,
		NagerClient:   nagerClient,
		IntentAgent:   intentAgent,
		DB:            db,
	}, nil
}
