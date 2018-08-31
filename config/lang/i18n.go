package lang

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"

	"github.com/qor/i18n"
	"github.com/qor/i18n/backends/yaml"
)

// I18n global transaltion
var tr *i18n.I18n

// InitI18N : Init i18n which was used as global
func InitI18N(path string) {
	i18n.Default = "vn"
	if path == "" {
		path = "./config/lang/locales/"
	}

	if tr == nil {
		tr = i18n.New(
			yaml.New(path), // load translations from the YAML files in directory `lang/locales`
		)
		if string(tr.T("VN", "res_msg.missing_info")) == "" {
			log.Panic("Init I18N failed!")
		}
	}
	log.Info("Init I18N successfully!")
}

// I18n : use for translation
func I18n() *i18n.I18n {
	return tr
}
