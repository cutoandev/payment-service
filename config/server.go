package config

import (
	paymentBUS "payment-service/bus"
	deliveryHTTP "payment-service/delivery/http"
	"fmt"
	"strconv"
	"net/http"
	"os"
	"time"

	"bitbucket.org/exgo-microservices/exgo-common/log"
	consulapi "github.com/hashicorp/consul/api"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	echoLog "github.com/labstack/gommon/log"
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
	initBUS := paymentBUS.PaymentBUS{
		CtxTimeout: time.Duration(timeout) * time.Second,
		Locale: "VN",
	}

	// Register Company handler
	httpCompanyHandler := deliveryHTTP.PaymentHandler{
		PaymentBUS: paymentBUS.NewCompanyBUS(initBUS),
	}
	deliveryHTTP.NewHTTPCompanyHandler(v, httpCompanyHandler)

}

// InitServer echo web server
func InitServer() {
	Server = echo.New()
	Server.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		HSTSMaxAge: 3600,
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
		return c.String(http.StatusOK, "User service is good")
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

func registerService(serviceName string) {
	productService := Node{
		Address:     Hostname(),
		Port:        Port(),
		serviceID:   serviceName,
		serviceName: serviceName,
	}

	registerServiceWithConsul(productService.Address, productService.Port,
		productService.serviceName, productService.serviceID)
}

func registerServiceWithConsul(address string, port int, serviceID string, serviceName string) error {
	config := consulapi.DefaultConfig()
	consul, err := consulapi.NewClient(config)
	if err != nil {
		return err
	}

	registration := new(consulapi.AgentServiceRegistration)

	registration.ID = serviceID
	registration.Name = serviceName
	registration.Address = address
	registration.Tags = []string{"user"}
	registration.Port = port
	registration.Check = new(consulapi.AgentServiceCheck)
	registration.Check.HTTP = fmt.Sprintf("http://%s:%v/payment-service/healthcheck",
		address, port)
	registration.Check.Interval = "30s"
	registration.Check.Timeout = "10s"

	err = consul.Agent().ServiceRegister(registration)
	if err != nil {
		return err
	}

	return nil
}
