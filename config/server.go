package config

import (
  "net/http"
  "os"
  paymentBUS "payment-service/bus"
  deliveryHTTP "payment-service/delivery/http"
  "payment-service/repository/dbhandler/pg"
  "strconv"
  "time"

  "gitlab.com/greensys1/common/log"
  redis "gitlab.com/greensys1/redis"
  "gitlab.com/greensys1/security/auth"
  "github.com/labstack/echo/v4"
  "github.com/labstack/echo/v4/middleware"
  echoLog "github.com/labstack/gommon/log"
  "github.com/labstack/gommon/random"
)

// Server API
var Server *echo.Echo

// Node will store information of service
type Node struct {
  Address     string
  Port        int
  serviceID   string
  serviceName string
}

/* Regsiter new handler
TODO: If you have new handler, It must be registered here!
*/
func registerHandler(v *echo.Group) {
  timeout, _ := strconv.Atoi(os.Getenv("CONTEXT_TIMEOUT"))
  initBUS := paymentBUS.BUS{
    Repo:       pg.NewPGRepository(DB()),
    CtxTimeout: time.Duration(timeout) * time.Second,
    Authen:     auth.JWT{},
  }
  // Register Company handler
  httpCompanyHandler := deliveryHTTP.PaymentHandler{
    BUS: paymentBUS.NewBUS(initBUS),
  }
  deliveryHTTP.NewHTTPPaymentHandler(v, httpCompanyHandler)
}

// ConnectRedis create redis connection
func ConnectRedis() {
  port, _ := strconv.Atoi(os.Getenv("REDIS_PORT"))
  db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
  redis.Connect(
    os.Getenv("REDIS_ADDR"),
    port,
    os.Getenv("REDIS_PASS"),
    db)
}

// RequestID middleware adds request ID
func RequestID(next echo.HandlerFunc) echo.HandlerFunc {
  return func(c echo.Context) error {
    if len(c.Request().Header.Get(echo.HeaderXRequestID)) == 0 {
      c.Request().Header.Set(echo.HeaderXRequestID, random.String(32))
    }
    return next(c)
  }
}

// InitServer echo web server
func InitServer() {
  ConnectRedis()

  Server = echo.New()
  Server.Use(RequestID)
  Server.Use(middleware.SecureWithConfig(middleware.SecureConfig{
    HSTSMaxAge: 3600,
  }))
  Server.Use(middleware.GzipWithConfig(middleware.GzipConfig{
    Level: 5,
  }))

  // Middleware
  loggerSetting(Server)
  // Server.Use(middleware.Gzip())
  Server.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{
    StackSize:         4 << 10, // 4 KB
    DisableStackAll:   true,
    DisablePrintStack: false,
  }))

  // CORS
  Server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
    AllowOrigins: []string{"*"},
    AllowMethods: []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
  }))

  Server.GET("/healthcheck", func(c echo.Context) error {
    return c.String(http.StatusOK, "Payment service is good")
  })

  // Versioning routes
  v1 := Server.Group("/v1")
  registerHandler(v1)

  //FIXME: Not finish yet
  // registerService(os.Getenv("SERVER_PORT"))
}

// Port of API service
func Port() int {
  if os.Getenv("SERVER_PORT") == "" {
    log.Fatal("SERVER_PORT is empty!")
  }

  p, err := strconv.Atoi(os.Getenv("SERVER_PORT"))
  if err != nil {
    log.Fatal(err)
  }
  return p
}

// Hostname will return host name of api
func Hostname() string {
  hn := os.Getenv("SERVER_HOSTNAME")
  if hn == "" {
    log.Fatal("SERVER_HOSTNAME is empty!")
  }
  return hn
}

// ------- Private Funcs -------
func loggerSetting(e *echo.Echo) {
  log.Logger().SetOutput(os.Stdout)
  log.Logger().SetLevel(echoLog.DEBUG)
  e.Logger = log.Logger()

  // Logger middleware logs the information about each HTTP request.
  e.Use(log.LoggerHandler)
  log.Info("Logger enabled!!")
}
