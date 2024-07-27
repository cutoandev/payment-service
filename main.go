package main

import (
  "gitlab.com/greensys1/common/lang"
  "payment-service/config"
  "strconv"

  "gitlab.com/greensys1/common/log"
)

func main() {
  // Init Logger
  log.InitLogger(false)
  // Init i18n
  lang.InitI18N("")
  // Init database
  config.InitDB()
  // Init Custom Validator
  config.InitCustomValidator()
  // Init server
  config.InitServer()
  // Run server
  port := 3000
  if configPort := config.Port(); configPort != 0 {
    port = configPort
  }
  config.Server.Logger.Fatal(config.Server.Start(":" + strconv.Itoa(port)))
}
