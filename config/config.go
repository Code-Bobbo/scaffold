package config

import (
	logs "scaffold/utils"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const(
	TimestampFormat = "2006-01-02 15:38:32"
)

func init() {
	logs.Info(nil, "开始加载程序配置")
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.AutomaticEnv()
	logLevel := viper.GetString("LOG_LEVEL")
	initLogLevel(logLevel)

}

func initLogLevel(level string) {
	if level == "debug" {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
	logrus.SetReportCaller(true) //提示文件名和行号
	logrus.SetFormatter(&logrus.JSONFormatter{TimestampFormat: TimestampFormat})
}
