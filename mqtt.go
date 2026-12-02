package main

import (
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var locations = map[string]string{
	"n_stairs":     "North Side Stairwell",
	"s_stairs":     "South Side Stairwell",
	"level_a":      "Level A Elevator Lobby",
	"level_1":      "Level 1 Elevator Lobby",
	"l_well":       "L Well",
	"outside_coho": "Outside Corner Store",
}

func (b *bridge) handleMQTT(client mqtt.Client, msg mqtt.Message) {
	payload := string(msg.Payload())

	switch msg.Topic() {
	case "letmein2/req":
		place, ok := locations[payload]
		if !ok {
			fmt.Printf("unknown location")
			return
		}
		fmt.Println("knock at", place)
		go b.ring(payload)
	case "letmein2/name":
		fmt.Printf("name: %q\n", payload)
	default:
		fmt.Printf("%s: %s\n", msg.Topic(), payload)
	}
}

func (b *bridge) startMQTT() {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", b.mqttHost, b.mqttPort))
	opts.SetClientID("letmein-phone")
	opts.OnConnect = func(client mqtt.Client) {
		fmt.Println("MQTT connected")
		for _, topic := range []string{"letmein2/req", "letmein2/name", "letmein2/ack", "letmein2/nvm", "letmein2/timeout"} {
			client.Subscribe(topic, 1, b.handleMQTT)
		}
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}
}
