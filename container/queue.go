package container

import (
	"fmt"
	"log"
	"time"

	"xelbot.com/reprogl/utils/queue"
)

func (app *Application) SetupQueue() error {
	client, err := getQueueClient(app.InfoLog)
	if err != nil {
		return err
	}

	app.Queue = client

	return nil
}

func getQueueClient(logger *log.Logger) (cl *queue.Client, err error) {
	var i int

	addr := fmt.Sprintf("%s:%d", cnf.GearmanHost, cnf.GearmanPort)
	for i < 10 {
		logger.Print("Trying to connect to queue")
		cl, err = queue.New(addr, logger)
		if err == nil {
			logger.Print("The queue is connected")

			return
		} else {
			logger.Print(err)
		}

		i++
		time.Sleep(2000 * time.Millisecond)
	}

	return nil, err
}
