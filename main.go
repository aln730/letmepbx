package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type bridge struct {
	mqttHost string
	mqttPort int
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("warning: couldn't load .env file, using the environment as is.")
	}

	broker, brokerFound := os.LookupEnv("LMI_BROKER")
	port, portFound := os.LookupEnv("LMI_BROKER_PORT")
	portNumber := 1883

	if !brokerFound {
		fmt.Println("error! LMI_BROKER not specified.")
		os.Exit(1)
	}

	if !portFound {
		fmt.Println("warning! LMI_BROKER_PORT not specified. Defaulting to 1883...")
	} else {
		portNumber, err = strconv.Atoi(port)
		if err != nil {
			ddd
			fmt.Println("error! LMI_BROKER_PORT must be a whole number.")
			os.Exit(1)
		}
	}

	b := bridge{broker, portNumber}
	fmt.Println("broker:", b.mqttHost, b.mqttPort)
}
