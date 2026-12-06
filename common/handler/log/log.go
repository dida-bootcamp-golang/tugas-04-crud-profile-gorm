package log

import "github.com/sirupsen/logrus"

// log print
func Logrus(logType, message string) { //  debug, info, warning, error, fatal, panic
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		DisableQuote:  true,
	})

	switch logType {
	case "debug":
		logrus.Debug(message)
	case "info":
		logrus.Info(message)
	case "warning":
		logrus.Warning(message)
	case "error":
		logrus.Error(message)
	case "fatal":
		logrus.Fatal(message)
	case "panic":
		logrus.Panic(message)
	default:
		logrus.Info(message)
	}
}
