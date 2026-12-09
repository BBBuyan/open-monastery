package api

import (
	"database/sql"

	_ "example.com/open-monastery/docs"

	"example.com/open-monastery/internal/api/controllers"
	"example.com/open-monastery/internal/api/middlewares"
	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/services"
	"example.com/open-monastery/internal/domain/enums"
	database "example.com/open-monastery/internal/infra/db"
	"example.com/open-monastery/internal/infra/password"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func addBook(
	db *sql.DB,
	api, authAPI *gin.RouterGroup,
) {
	bookRepository := database.NewBookRepo(db)
	bookService := services.NewBookService(bookRepository)
	bookHandler := controllers.NewBookController(bookService)

	books := api.Group("/monasteries/:id/books")
	{
		books.GET("/:bookId", withProblemDetails(bookHandler.GetBook))
		books.GET("", withProblemDetails(bookHandler.GetBooks))
		books.GET("/:bookId/categories", withProblemDetails(bookHandler.GetBookCategories))
	}
	authAPI.POST(
		"/monasteries/:id/books",
		withProblemDetails(middlewares.RequireRole(enums.Manager)),
		withProblemDetails(bookHandler.AddBook),
	)
	authAPI.PUT(
		"/monasteries/:id/books/:bookId",
		withProblemDetails(middlewares.RequireRole(enums.Manager)),
		withProblemDetails(bookHandler.UpdateBook),
	)
	authAPI.DELETE(
		"/monasteries/:id/books/:bookId",
		withProblemDetails(middlewares.RequireRole(enums.Manager)),
		withProblemDetails(bookHandler.DeleteBook),
	)
}
func addCategory(
	db *sql.DB,
	api, authAPI *gin.RouterGroup,
) {
	categoryRepository := database.NewCategoryRepo(db)
	categoryService := services.NewCategoryService(categoryRepository)
	categoryHandler := controllers.NewCategoryController(categoryService)

	categories := api.Group("/monasteries/:id/categories")
	{
		categories.GET("", withProblemDetails(categoryHandler.GetCategories))
		categories.GET("/:categoryId/books", withProblemDetails(categoryHandler.GetBooksByCategoryId))
	}
	authCategories := authAPI.Group("/monasteries/:id/categories",
		withProblemDetails(middlewares.RequireRole(enums.Manager)))
	authCategories.POST("", withProblemDetails(categoryHandler.AddCategory))
	authCategories.DELETE("/:categoryId", withProblemDetails(categoryHandler.DeleteCategory))
	authCategories.POST("/:categoryId/books", withProblemDetails(categoryHandler.AddBook))
	authCategories.DELETE("/:categoryId/books/:bookId", withProblemDetails(categoryHandler.RemoveBook))
}

func addMonastery(
	db *sql.DB,
	api, authAPI *gin.RouterGroup,
) {
	monasteryService := services.NewMonasteryService(database.NewMonasteryRepo(db))
	monasteryHandler := controllers.NewMonasteryController(monasteryService)
	monasteries := api.Group("/monasteries")
	{
		monasteries.GET("/:id", withProblemDetails(monasteryHandler.GetMonastery))
		monasteries.GET("", withProblemDetails(monasteryHandler.GetMonasteries))
	}
	adminMonasteries := authAPI.Group("/monasteries", withProblemDetails(middlewares.RequireRole(enums.Admin)))
	adminMonasteries.POST("", withProblemDetails(monasteryHandler.AddMonastery))
}

func addReadings(db *sql.DB, authApi *gin.RouterGroup) {
	readingRepository := database.NewReadingRepository(db)
	readingService := services.NewReadingService(readingRepository)
	readingHandler := controllers.NewReadingController(readingService)
	authApi.POST("/monasteries/:id/readings", withProblemDetails(readingHandler.AddReading))
}

func addMonk(db *sql.DB, authApi *gin.RouterGroup) {
	monkService := services.NewMonkService(database.NewMonkRepository(db))
	monkHandler := controllers.NewMonkController(monkService)
	monk := authApi.Group("/monk",
		withProblemDetails(middlewares.RequireRole(enums.Monk)))
	monk.GET("/readings", withProblemDetails(monkHandler.GetReadings))
	monk.GET("/readings/:readingId", withProblemDetails(monkHandler.GetReading))
	monk.POST("/readings/:readingId/claim", withProblemDetails(monkHandler.ClaimReading))
}

func addManager(db *sql.DB, authApi *gin.RouterGroup) {
	managerService := services.NewManagerService(database.NewManagerRepository(db))
	managerHandler := controllers.NewManagerController(managerService)
	manager := authApi.Group("/manager",
		withProblemDetails(middlewares.RequireRole(enums.Manager)))
	manager.GET("/books", withProblemDetails(managerHandler.GetBooks))
	manager.GET("/readings", withProblemDetails(managerHandler.GetReadings))
	manager.GET("/readings/:readingId", withProblemDetails(managerHandler.GetReading))
	manager.POST("/readings/:readingId/assign", withProblemDetails(managerHandler.AssignReading))
	manager.GET("/monks", withProblemDetails(managerHandler.GetMonks))
}

func addUsers(db *sql.DB, authApi *gin.RouterGroup) {
	userRepository := database.NewUserRepository(db)
	userService := services.NewUserService(userRepository)
	userHandler := controllers.NewUserController(userService)
	authApi.GET("/users/me/readings", withProblemDetails(userHandler.GetMyReadings))
}

func addSwagger(
	r *gin.Engine,
) {
	r.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)
}
func addAuth(
	db *sql.DB,
	api *gin.RouterGroup,
	tokenIssuer abstractions.TokenIssuer,
) {
	authRepo := database.NewAuthRepository(db)
	passHasher := password.NewArgonPasswordHasher()
	authService := services.NewAuthService(authRepo, passHasher, tokenIssuer)
	authController := controllers.NewAuthController(authService)

	api.POST("/auth/login", withProblemDetails(authController.Login))
	api.POST("/auth/register", withProblemDetails(authController.RegisterUser))
	api.POST("/auth/promotion/monk", withProblemDetails(authController.PromoteToMonk))
}

func RegisterAPI(
	db *sql.DB,
	tokenIssuer abstractions.TokenIssuer,
) *gin.Engine {
	r := gin.Default()
	authFunc := middlewares.RequireAuth(tokenIssuer.ValidateToken)

	api := r.Group("/api/v1")
	authApi := api.Group("", authFunc)

	addAuth(db, api, tokenIssuer)
	addBook(db, api, authApi)
	addCategory(db, api, authApi)
	addReadings(db, authApi)
	addMonk(db, authApi)
	addManager(db, authApi)
	addUsers(db, authApi)
	addMonastery(db, api, authApi)

	addSwagger(r)

	return r
}
