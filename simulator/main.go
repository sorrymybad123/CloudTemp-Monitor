package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// TemperatureMessage represents the temperature message format
type TemperatureMessage struct {
	Temperature float64 `json:"temperature"`
	Timestamp   string  `json:"timestamp"`
}

var (
	mqttBroker   string
	topic        string
	clientID     string
	thingName    string
	messageInterval time.Duration
	baseTemp     float64
)

func init() {
	mqttBroker = getEnv("MQTT_BROKER", "ssl://<your-iot-endpoint>.amazonaws.com:8883")
	topic = getEnv("MQTT_TOPIC", "home/temperature")
	clientID = getEnv("CLIENT_ID", "temp-simulator")
	thingName = getEnv("THING_NAME", "cloudtemp-thing")

	intervalStr := getEnv("MESSAGE_INTERVAL", "10")
	interval, err := time.ParseDuration(intervalStr + "s")
	if err != nil {
		messageInterval = 10 * time.Second
	} else {
		messageInterval = interval
	}

	baseTemp = 25.0
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func generateTemperature(base float64) float64 {
	// Generate realistic temperature fluctuation
	// Uses sine wave for pattern + random noise
	now := time.Now().Unix()
	sineComponent := math.Sin(float64(now)/300) * 5.0 // +/- 5 degrees variation
	randomComponent := (rand.Float64() - 0.5) * 2.0   // +/- 1 degree random noise

	temp := base + sineComponent + randomComponent

	// Ensure temperature stays within reasonable bounds
	if temp < 15 {
		temp = 15
	} else if temp > 40 {
		temp = 40
	}

	return temp
}

func publishTemperature(client mqtt.Client, baseTemp float64) {
	temp := generateTemperature(baseTemp)
	timestamp := time.Now().UTC().Format(time.RFC3339)

	message := TemperatureMessage{
		Temperature: temp,
		Timestamp:   timestamp,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		fmt.Printf("Error marshaling message: %v\n", err)
		return
	}

	token := client.Publish(topic, 0, false, string(payload))
	token.Wait()

	if token.Error() != nil {
		fmt.Printf("Error publishing message: %v\n", token.Error())
		return
	}

	fmt.Printf("[%s] Published: %.2f°C\n", timestamp, temp)
}

func connectMQTT() mqtt.Client {
	// Note: In production, you would configure TLS certificates from AWS IoT
	// For now, this is a placeholder showing the connection logic

	opts := mqtt.NewClientOptions()
	opts.AddBroker(mqttBroker)
	opts.SetClientID(clientID)
	// opts.SetTLSConfig(tlsConfig) // Add TLS config with AWS IoT certificates
	opts.SetAutoReconnect(true)
	opts.SetKeepAlive(60 * time.Second)

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		fmt.Printf("Failed to connect to MQTT broker: %v\n", token.Error())
		os.Exit(1)
	}

	fmt.Printf("Connected to MQTT broker: %s\n", mqttBroker)
	fmt.Printf("Publishing to topic: %s\n", topic)
	fmt.Printf("Message interval: %v\n", messageInterval)
	fmt.Printf("Alert threshold: 30.0°C\n")

	return client
}

func main() {
	fmt.Println("CloudTemp Simulator")
	fmt.Println("===================")

	// Connect to MQTT broker
	client := connectMQTT()
	defer client.Disconnect(250)

	// Start publishing temperature readings
	ticker := time.NewTicker(messageInterval)
	defer ticker.Stop()

	fmt.Println("\nStarting temperature simulation...")
	fmt.Println("Press Ctrl+C to stop\n")

	for range ticker.C {
		publishTemperature(client, baseTemp)
	}
}
