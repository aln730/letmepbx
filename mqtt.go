package main

import (
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var client mqtt.Client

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
	fmt.Printf("MQTT received: %s %q\n", msg.Topic(), payload)

	switch msg.Topic() {
	case "letmein2/req":
		_, ok := locations[payload]
		if !ok {
			fmt.Printf("unknown location")
			return
		}
		select {
		case <-b.names:
		default:
		}
		go b.startKnock(payload)
	case "letmein2/name":
		select {
		case b.names <- payload:
		default:
		}
	case "letmein2/ack", "letmein2/nvm", "letmein2/timeout":
		_, ok := locations[payload]
		if !ok {
			fmt.Println("unknown location:", payload)
			return
		}
		fmt.Println(msg.Topic(), "at", locations[payload])
		b.hangup(payload, "")
	default:
		fmt.Printf("%s: %s\n", msg.Topic(), payload)
	}
}

func (b *bridge) startKnock(location string) {
	name := ""
	select {
	case name = <-b.names:
	case <-time.After(1500 * time.Millisecond):
		fmt.Println("no name bruh")
	}
	fmt.Printf("%s knocked at %s\n", name, locations[location])
	b.ring(location, name)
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

	client = mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}
}
