package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/evermind/digital-tombstone/internal/handler"
	"github.com/evermind/digital-tombstone/internal/llm"
	"github.com/evermind/digital-tombstone/internal/repository/memory"
	"github.com/evermind/digital-tombstone/internal/service"
	"github.com/evermind/digital-tombstone/pkg/auth"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}
	jwtMgr := auth.NewJWTManager(jwtSecret, 24*time.Hour)

	store := memory.NewStore()
	userRepo := &memory.UserRepo{Store: store}
	deceasedRepo := &memory.DeceasedRepo{Store: store}
	proofRepo := &memory.DeathProofRepo{Store: store}
	familyRepo := &memory.FamilyRelationRepo{Store: store}
	personRepo := &memory.DigitalPersonRepo{Store: store}
	memoryRepo := &memory.MemoryRepo{Store: store}
	convRepo := &memory.ConversationRepo{Store: store}
	quotaRepo := &memory.DailyQuotaRepo{Store: store}
	importRepo := &memory.ImportJobRepo{Store: store}
	orderRepo := &memory.OrderRepo{Store: store}
	subRepo := &memory.SubscriptionRepo{Store: store}

	perm := service.NewPermission(userRepo, deceasedRepo, personRepo, familyRepo, proofRepo)
	authSvc := service.NewAuthService(userRepo, jwtMgr)
	deceasedSvc := service.NewDeceasedService(deceasedRepo, proofRepo, perm)
	personSvc := service.NewPersonService(personRepo, deceasedRepo, proofRepo, memoryRepo, perm)
	// 初始化 LLM Provider
	var llmProvider llm.LLMProvider
	var err error
	
	// 尝试从环境变量加载多 Provider 配置
	multiProvider, err := llm.LoadFromEnv()
	if err == nil && len(multiProvider.providers) > 0 {
		llmProvider = multiProvider
		log.Printf("✅ LLM Multi-Provider loaded (default: %s)", multiProvider.defaultID)
	} else {
		// 降级到 Mock Provider
		llmProvider = &llm.MockProvider{}
		log.Printf("⚠️  Using Mock LLM Provider (no API key configured)")
	}
	
	chatSvc := service.NewChatService(convRepo, personRepo, memoryRepo, quotaRepo, orderRepo, perm, llmProvider)

	authH := handler.NewAuthHandler(authSvc)
	deceasedH := handler.NewDeceasedHandler(deceasedSvc)
	personH := handler.NewPersonHandler(personSvc)
	chatH := handler.NewChatHandler(chatSvc)
	importH := handler.NewImportHandler(importRepo, perm)
	paymentH := handler.NewPaymentHandler(orderRepo, subRepo)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(handler.AuthMiddleware(jwtMgr))

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)
		r.With(handler.RequireAuth).Get("/auth/me", authH.Me)

		r.Route("/deceased", func(r chi.Router) {
			r.With(handler.RequireAuth).Post("/", deceasedH.Create)
			r.With(handler.RequireAuth).Get("/{id}", deceasedH.Get)
			r.With(handler.RequireAuth).Post("/proof", deceasedH.SubmitProof)
			r.With(handler.RequireAuth).Get("/{id}/proof", deceasedH.GetProof)
		})

		r.Route("/persons", func(r chi.Router) {
			r.With(handler.RequireAuth).Post("/", personH.Create)
			r.Get("/{id}", personH.Get)
			r.With(handler.RequireAuth).Put("/{id}/access", personH.UpdateAccess)
		})

		r.Route("/chat", func(r chi.Router) {
			r.With(handler.RequireAuth).Post("/send", chatH.SendMessage)
			r.With(handler.RequireAuth).Get("/persons/{id}/quota", chatH.GetQuota)
			r.With(handler.RequireAuth).Get("/persons/{id}/history", chatH.ListHistory)
		})

		r.Route("/import", func(r chi.Router) {
			r.With(handler.RequireAuth).Post("/", importH.Create)
		})

		r.Route("/orders", func(r chi.Router) {
			r.With(handler.RequireAuth).Post("/", paymentH.CreateOrder)
			r.With(handler.RequireAuth).Post("/{orderId}/simulate-pay", paymentH.SimulatePay)
		})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("🚀 EverMind server starting on %s", addr)
	log.Printf("📦 Database: %s", dbPath)
	log.Printf("🔑 JWT Secret: %s", jwtSecret)
	
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
}
}
