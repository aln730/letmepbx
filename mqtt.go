package main

import (
    "fmt"
    "log"

    mqtt "github.com/eclipse/paho.mqtt.golang"
)

func (b *bridge) startMQTT() {
    handler := func(client mqtt.Client, msg mqtt.Message) {
    	fmt.Printf("%s: %s\n", msg.Topic(), msg.Payload())
    }

    opts := mqtt.NewClientOptions()
    opts.AddBroker(fmt.Sprintf("tcp://%s:%d", b.mqttHost, b.mqttPort))
    opts.SetClientID("letmein-phone")
    opts.OnConnect = func(client mqtt.Client) {
        fmt.Println("MQTT connected")
	for _, topic := range []string{"letmein2/req", "letmein2/name", "letmein2/ack", "letmein2/nvm", "letmein2/timeout"} {
	    client.Subscribe(topic, 1, handler)
	}
    }

    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        log.Fatal(token.Error())
    }
}
