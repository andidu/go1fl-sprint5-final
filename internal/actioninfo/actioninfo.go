package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, entry := range dataset {
		var parsingError = dp.Parse(entry)
		if parsingError != nil {
			log.Println(parsingError)
		}
		var activityInfo, activityInfoError = dp.ActionInfo()
		if activityInfoError != nil {
			log.Println(activityInfoError)
		} else {
			fmt.Println(activityInfo)
		}
	}
}
