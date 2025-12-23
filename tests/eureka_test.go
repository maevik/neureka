package goeurekaclient

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Maevik/neureka"
)

func TestAddress(t *testing.T) {
	addr := neureka.NewAddress("TEST", "http", "127.0.0.1", "8080", "/health")
	fmt.Println("-----------Service address test----------------")
	fmt.Println(addr.Check())
	fmt.Println(addr.HealthUrl)
	fmt.Println(addr.Url())
	fmt.Println(addr.AppName)
}

func TestApp(t *testing.T) {
	app := neureka.NewApp("TEST")
	app.AddHost("http", "127.0.0.1", "8080", "/health")
	fmt.Println("-----------Application information test----------------")
	fmt.Println(app.Name)
	fmt.Println(app.Hosts)
	fmt.Println(app.GetAnUrl())
	fmt.Println(app.Hosts)
}

func TestEurekaConf(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090
	fmt.Println("-----------Eureka configuration test----------------")
	fmt.Println(cnf)
	fmt.Println(cnf.Id())
	fmt.Println(cnf.HostName())
}

func TestEurekaRegister(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP8"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090

	ins := neureka.NewEurekaAppInstance(cnf)
	err := neureka.EurekaRegist(cnf.EurekaServerAddress, cnf.Authorization, ins)
	fmt.Println("-----------Eureka registration test----------------")
	fmt.Println("Registration error >>", err)
}

func TestEurekaHeartBeat(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP8"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090

	fmt.Println("-----------Eureka heartbeat test----------------")
	fmt.Println(time.Now())
	time.Sleep(time.Second * 5)
	err := neureka.EurekaHeartBeat(cnf.EurekaServerAddress, cnf.Authorization, cnf.AppName, cnf.Id())
	fmt.Println("Heartbeat error >>", err)
}

func TestEurekaApp(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP8"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090
	fmt.Println("-----------Eureka application list fetch test----------------")
	resp, err := neureka.EurekaGetApp(cnf.EurekaServerAddress, cnf.Authorization, "DEFAULT-EUREKA-APP0")
	fmt.Println("Error fetching application >>", err)
	res, _ := json.Marshal(resp)
	fmt.Println("Fetched application information >>", string(res))
}

func TestEurekaAppAll(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	fmt.Println("-----------Eureka full application list fetch test----------------")
	resp, err := neureka.EurekaGetAppAll(cnf.EurekaServerAddress, cnf.Authorization)
	fmt.Println("Error fetching all applications >>", err)
	res, _ := json.Marshal(resp)
	fmt.Println("Fetched information for all applications >>", string(res))
}

func TestEurekaDeleteApp(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP8"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090
	err := neureka.EurekaDeleteApp(cnf.EurekaServerAddress, cnf.Authorization, cnf.AppName, cnf.Id())
	fmt.Println("-----------Eureka application deletion test----------------")
	fmt.Println("Error deleting application >>", err)
}

func TestEurekaAppsCache(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP8"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8090

	err := neureka.Start(cnf, true)
	fmt.Println("-----------Eureka client service startup test----------------")
	fmt.Println("Eureka client service startup error >>", err)

	time.Sleep(time.Second * 10)
	ul, err := neureka.GetAppUrl(cnf.EurekaName, "DEFAULT-EUREKA-APP0")
	fmt.Println("Error getting application service address >>", err)
	fmt.Println("Retrieved application service address >>", ul)
	fmt.Println("Retrieved application service address >>", ul)
	fmt.Println("Retrieved application service address >>", ul)
}

func TestEurekaBatch(t *testing.T) {
	cnf := neureka.NewEurekaConf("default")
	cnf.AppName = "DEFAULT-EUREKA-APP9"
	cnf.Authorization = "Basic cm9vdDpyb290"
	cnf.EurekaServerAddress = "http://127.0.0.1:8080"
	cnf.Apps = []string{"DEFAULT-EUREKA-APP0", "DEFAULT-EUREKA-APP1"}
	cnf.InstanceIp = "127.0.0.1"
	cnf.InstancePort = 8190

	cnfs := []neureka.EurekaClientConfig{cnf}
	err := neureka.StartBatch(cnfs, true)
	fmt.Println("-----------Eureka client service batch startup test----------------")
	fmt.Println("Eureka client service batch startup error >>", err)
	time.Sleep(time.Second * 10)
	ul, err := neureka.GetAppUrl(cnf.EurekaName, "DEFAULT-EUREKA-APP0")
	fmt.Println("Error getting application service address >>", err)
	fmt.Println("Retrieved application service address >>", ul)
	fmt.Println("Retrieved application service address >>", ul)
	fmt.Println("Retrieved application service address >>", ul)
}
