package neureka

import (
	"sync"
	"time"

	"log"
)

var (
	// Concurrency control.
	ch = make(chan int, 10)
)

// StartBatch starts the Eureka clients as a batch.
func StartBatch(cnfs []EurekaClientConfig, debug bool) error {
	for _, cnf := range cnfs {
		eureka := NewEurekaAppInstance(cnf)

		// Delete the old registration before registering at startup if requested.
		if cnf.DropOldInstanceWhenStart {
			DropOldInstance(cnf)
		}

		// Register the new application.
		err := EurekaRegist(cnf.EurekaServerAddress, cnf.Authorization, eureka)
		if err != nil {
			if debug {
				log.Printf("Eureka Client StartBatch error: %s", err.Error())
			}
			return err
		}

		// Start renewing the registration with heartbeats.
		secs := cnf.RenewalIntervalInSecs
		if secs > 10 {
			secs -= 5
		}

		// Calculate the number of retries after a failed heartbeat renewal.
		tims := cnf.RenewalIntervalInSecs / 2
		if tims <= 0 {
			tims = 1
		}

		go func(cf EurekaClientConfig) {
			t := time.NewTicker(time.Second * time.Duration(secs))
			for {
				keepMeAlive(cf, tims)
				<-t.C
			}
		}(cnf)
	}

	// Maintain application lists in batches.
	keepAppCacheBatch(cnfs, debug)

	return nil
}

// Start starts the Eureka client.
func Start(cnf EurekaClientConfig, debug bool) error {
	eureka := NewEurekaAppInstance(cnf)

	// Delete the old registration before registering at startup if requested.
	if cnf.DropOldInstanceWhenStart {
		DropOldInstance(cnf)
	}

	// Register the new application.
	err := EurekaRegist(cnf.EurekaServerAddress, cnf.Authorization, eureka)
	if err != nil {
		if debug {
			log.Printf("Eureka Client Start error: %s", err.Error())
		}
		return err
	}

	// Start renewing the registration with heartbeats.
	secs := cnf.RenewalIntervalInSecs
	if secs <= 0 {
		secs = 10 // Default to 10 seconds if unset or invalid.
	} else if secs > 10 {
		secs -= 5
	}

	// Calculate the number of retries after a failed heartbeat renewal.
	tims := cnf.RenewalIntervalInSecs / 2
	if tims <= 0 {
		tims = 1
	}

	go func(cf EurekaClientConfig) {
		t := time.NewTicker(time.Second * time.Duration(secs))
		for {
			keepMeAlive(cf, tims)
			<-t.C
		}
	}(cnf)

	// Start maintaining the application list cache.
	go func(cf EurekaClientConfig) {
		refreshSecs := cf.AppRefreshSecs
		if refreshSecs <= 0 {
			refreshSecs = 30
		}

		t := time.NewTicker(time.Second * time.Duration(refreshSecs))
		for {
			keepAppCache(cf, debug)
			<-t.C
		}
	}(cnf)

	return nil
}

// StartForKeeper starts only application list maintenance.
func StartForKeeper(cnf EurekaClientConfig, debug bool) {
	// Start maintaining the application list cache.
	go func(cf EurekaClientConfig) {
		t := time.NewTicker(time.Second * time.Duration(cnf.AppRefreshSecs))
		for {
			keepAppCache(cf, debug)
			<-t.C
		}
	}(cnf)
}

// StartForKeeperBatch starts only application list maintenance for a batch.
func StartForKeeperBatch(cnfs []EurekaClientConfig, debug bool) {
	// Maintain application lists in batches.
	keepAppCacheBatch(cnfs, debug)
}

// DropOldInstance deletes old application instances.
func DropOldInstance(cnf EurekaClientConfig) {
	info, err := EurekaGetApp(cnf.EurekaServerAddress, cnf.Authorization, cnf.AppName)
	if err != nil {
		return
	}

	app := info.Application

	for _, ins := range app.Instance {
		EurekaDeleteApp(cnf.EurekaServerAddress, cnf.Authorization, cnf.AppName, ins.InstanceId)
	}
}

// keepMeAlive keeps this service alive.
func keepMeAlive(cnf EurekaClientConfig, tm int64) error {
	for i := int64(0); i < tm; i++ {
		err := EurekaHeartBeat(cnf.EurekaServerAddress, cnf.Authorization, cnf.AppName, cnf.Id())

		if err == nil {
			return nil
		}

		// The heartbeat failed, possibly due to a network issue. Retry.
		time.Sleep(time.Second * 2)
	}

	// If repeated attempts fail, register again.
	e := NewEurekaAppInstance(cnf)
	return EurekaRegist(cnf.EurekaServerAddress, cnf.Authorization, e)
}

// keepAppCache maintains the application list.
func keepAppCache(cnf EurekaClientConfig, debug bool) {
	if len(cnf.Apps) > 0 {
		for _, name := range cnf.Apps {
			info, err := EurekaGetApp(cnf.EurekaServerAddress, cnf.Authorization, name)
			if err != nil {
				if debug {
					log.Printf("Eureka Client EurekaGetApp error: %s", err.Error())
				}
				continue
			}

			globalEurekaAppCache.Save(cnf.EurekaName, info.Application)
		}
	} else {
		infos, err := EurekaGetAppAll(cnf.EurekaServerAddress, cnf.Authorization)
		if err != nil {
			if debug {
				log.Printf("Eureka Client EurekaGetApp error: %s", err.Error())
			}
		}

		for _, info := range infos.Applications.Application {
			globalEurekaAppCache.Save(cnf.EurekaName, info)
		}
	}
}

// keepAppCacheBatch maintains application lists in batches.
func keepAppCacheBatch(cnfs []EurekaClientConfig, debug bool) {
	waitGroup := sync.WaitGroup{}
	for _, cnf := range cnfs {
		ch <- 1
		waitGroup.Add(1)

		go keepAppCache(cnf, debug)

		waitGroup.Done()
		<-ch
	}
	waitGroup.Wait()
}
