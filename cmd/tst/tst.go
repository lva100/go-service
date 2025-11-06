package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/lva100/go-service/pkg/logger"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/debug"
)

type myService struct {
	tst         string
	logInstance *logger.Logger
}

func NewMyService(t string, log *logger.Logger) *myService {
	return &myService{
		tst:         t,
		logInstance: log,
	}
}

func (m *myService) Execute(args []string, r <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {

	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue
	tick := time.Tick(5 * time.Second)

	status <- svc.Status{State: svc.StartPending}

	status <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

loop:
	for {
		select {
		case <-tick:
			log.Print("Tick Handled...!")
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				status <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				log.Print("Shutting service...!")
				break loop
			case svc.Pause:
				status <- svc.Status{State: svc.Paused, Accepts: cmdsAccepted}
			case svc.Continue:
				status <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
			default:
				log.Printf("Unexpected service control request #%d", c)
			}
		}
	}

	status <- svc.Status{State: svc.StopPending}
	return false, 0
}

func runService(name string, isDebug bool, s *myService) {
	if isDebug {
		err := debug.Run(name, s)
		if err != nil {
			log.Fatalln("Error running service in debug mode.")
		}
	} else {
		err := svc.Run(name, s)
		if err != nil {
			log.Fatalln("Error running service in Service Control mode.")
		}
	}
}

func main() {
	var s *myService
	var logInstance *logger.Logger

	f, err := os.OpenFile("D:\\OtkrepService\\debug.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalln(fmt.Errorf("error opening file: %v", err))
	}
	defer f.Close()

	log.SetOutput(f)
	logInstance, err = logger.NewLogger("D:\\OtkrepService\\debug1111.log")
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	s = NewMyService("Hello", logInstance)

	log.Print("Started...!")
	runService("OtkrepService", false, s)
}
