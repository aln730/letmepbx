package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type bridge struct {
	mqttHost  string
	mqttPort  int
	ariURL    string
	ariUser   string
	ariPass   string
	endpoints []string
}

func main() {
	godotenv.Load()

	port, err := strconv.Atoi(os.Getenv("LMI_BROKER_PORT"))
	if err != nil {
		port = 1883 // Set a reasonable default.
	}

	b := bridge{
		mqttHost:  os.Getenv("LMI_BROKER"),
		mqttPort:  port,
		ariURL:    strings.TrimRight(os.Getenv("ARI_URL"), "/"),
		ariUser:   os.Getenv("ARI_USER"),
		ariPass:   os.Getenv("ARI_PASS"),
		endpoints: strings.Split(os.Getenv("PHONE_ENDPOINTS"), ","),
	}

	fmt.Println("broker:", b.mqttHost, b.mqttPort)
	fmt.Println("ARI:", b.ariURL, "user", b.ariUser)
	fmt.Println("endpoints:", b.endpoints)
	
	b.startMQTT()
	select {}
}
