package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/booking_service/internal/config"
	"github.com/booking_service/internal/domain/entity"
	"github.com/booking_service/internal/domain/service"
	"github.com/booking_service/internal/htttp/handler"
	"github.com/booking_service/internal/htttp/middleware"
	"github.com/booking_service/internal/infrastructure/conference"
	"github.com/booking_service/internal/repository"
	"github.com/booking_service/internal/usecase"
	"github.com/booking_service/pkg/database"
	"github.com/booking_service/pkg/jwt"
	"github.com/booking_service/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type app struct {
	Cfg      *config.Config
	FiberApp *fiber.App
	Storage  *pgxpool.Pool
	Logger   *slog.Logger
}

func InitApp(ctx context.Context, cfg *config.Config) *app {

	// подключаем логгер
	logger := logger.InitLogger(&cfg.Logger)

	// подключаем пул соединений postgres
	pool, err := database.NewPostgresPoolConnection(ctx, &cfg.Postgres)
	if err != nil {
		logger.Error("Failed to connect postges DB", "error", err)
		os.Exit(1)
	}
	logger.Info("Successfully connected to postgres DB")

	// подключаем фреймворк fiber
	fiberApp := fiber.New(fiber.Config{
		Prefork: false,
	})

	// подключаем сервисы
	JWTService := jwt.NewJWTService(&cfg.JWT)
	slotGenerator := service.NewSlotGenerator()
	confService := conference.NewMockConferenceService(0.5, 500*time.Millisecond)

	// подключаем менеджер транзакций
	txManager := repository.NewTxManager(pool)

	// подключаем useCase
	authUseCase := usecase.NewAuthUseCase(JWTService, txManager)
	roomUseCase := usecase.NewRoomUseCase(txManager)
	scheduleUsecase := usecase.NewScheduleUseCase(txManager, *slotGenerator)
	bookingUseCase := usecase.NewBookingUseCase(txManager, confService)
	slotUseCase := usecase.NewSlotUseCase(txManager, *slotGenerator)

	// подключаем хэндлеры
	authHandler := handler.NewAuthHandler(logger, authUseCase)
	roomHandler := handler.NewRoomHandler(logger, roomUseCase)
	scheduleHandler := handler.NewScheduleHandler(logger, scheduleUsecase)
	bookingHandler := handler.NewBookingHandler(logger, bookingUseCase)
	slotHandler := handler.NewSlotHandler(logger, slotUseCase)
	infoHandler := handler.NewInfoHandler(logger)

	//подключим middleware
	middleware := middleware.NewMiddlewareService(JWTService, logger)

	// подключаем роуты

	// роуты без авторизации
	fiberApp.Get("/_info", infoHandler.Info)
	fiberApp.Post("/dummyLogin", authHandler.DummyLogin)
	fiberApp.Post("/register", authHandler.Register)
	fiberApp.Post("/login", authHandler.Login)

	// роут документации
	fiberApp.Get("/swagger/*", swagger.HandlerDefault)

	// роуты с авторизацией
	protected := fiberApp.Group("/", middleware.AuthMiddleware())

	// роуты room
	roomGroup := protected.Group("/rooms")
	roomGroup.Post("/create", middleware.RequreRole(string(entity.RoleAdmin)), roomHandler.CreateRoom)
	roomGroup.Get("/list", middleware.RequreRole(string(entity.RoleAdmin), string(entity.RoleUser)), roomHandler.RoomsList)

	// schedule
	protected.Post("/rooms/:roomId/schedule/create", middleware.RequreRole(string(entity.RoleAdmin)), scheduleHandler.CreateSchedule)

	//booking
	bookingGroup := protected.Group("/bookings")
	bookingGroup.Post("/create", middleware.RequreRole(string(entity.RoleUser)), bookingHandler.CreateBooking)
	bookingGroup.Post("/:bookingId/cancel", middleware.RequreRole(string(entity.RoleUser)), bookingHandler.CancelBooking)
	bookingGroup.Get("/my", middleware.RequreRole(string(entity.RoleUser)), bookingHandler.GetUserBookings)
	bookingGroup.Get("/list", middleware.RequreRole(string(entity.RoleAdmin)), bookingHandler.GetAllBookings)

	//slots
	protected.Get("/rooms/:roomId/slots/list", middleware.RequreRole(string(entity.RoleAdmin), string(entity.RoleUser)), slotHandler.GetAvaliableSlots)

	return &app{
		Cfg:      cfg,
		FiberApp: fiberApp,
		Storage:  pool,
		Logger:   logger,
	}
}

func (a *app) Start(ctx context.Context) {
	a.Logger.Info("App started", "port", a.Cfg.Server.Port)

	go func() {
		err := a.FiberApp.Listen(fmt.Sprintf(":%v", a.Cfg.Server.Port))
		if err != nil {
			a.Logger.Error("Failed to start app", "error", err)
			os.Exit(1)
		}
	}()
}

func (a *app) Stop(ctx context.Context) {
	a.Logger.Info("[!] Shutting down...")

	// закрываем пул соединений
	database.ClosePostgresPoolConnection(a.Storage)

	// закрываем соединения с сервером
	if err := a.FiberApp.ShutdownWithContext(ctx); err != nil {
		a.Logger.Error("Failed shutdown", "error", err)
		os.Exit(1)
	}

	a.Logger.Info("Gracefully stopped")
}
