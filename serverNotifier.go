package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/go-toast/toast"
	"golang.org/x/crypto/ssh"
)

type Command struct {
	Cmd         string
	Interval    time.Duration
}

func main() {
	remoteUser, foundUser := os.LookupEnv("SERVER_USER")
	remoteAddr, foundIP := os.LookupEnv("SERVER_IP")
	remotePass, foundPass := os.LookupEnv("SERVER_PASS")

	if !foundUser || !foundIP || !foundPass {
		fmt.Println("SERVER_USER is not set. Please set in environment variables and restart the program.")
		return
	}

	commands := map[string]Command {
		"Uptime": {Cmd: "uptime -p", Interval: 2 * time.Hour},
		"CPU":    {Cmd: "grep 'cpu ' /proc/stat | awk '{usage=($2+$4)*100/($2+$4+$5)} END {print usage \"%\"}'", Interval: 1 * time.Minute},
		"Memory": {Cmd: "free -h", Interval: 1 * time.Minute},
		"Disk":   {Cmd: "df -h", Interval: 30 * time.Minute},
		"Docker": {Cmd: "docker ps -a", Interval:  30 * time.Minute},
		"Temps":  {Cmd: "sensors | grep temp1", Interval: 10 * time.Second},
	}

	fmt.Println("--- Checking Remote Server Stats ---")
	// Launch a go routine for each command on its own interval
	for name, cmd := range commands {
		go func(name string, cmd Command) {
			ticker := time.NewTicker(cmd.Interval)
			defer ticker.Stop()

			for {
				fmt.Printf("Fetching %s...\n", name)
				output, err := runRemoteCommand(remoteUser, remoteAddr, remotePass, cmd.Cmd)
				if err != nil {
					log.Printf("Error fetching %s: %v", name, err)
				} else {
					fmt.Printf("--- %s ---\n%s\n", name, output)
				}

				// specific handling for Temps
				if name == "Temps" {
					checkTemps(output)
				}

				<-ticker.C // wait for the next tick to run again
			}
		}(name, cmd)
		
	}
	select {} // keep main alive
}

// runRemoteCommand connects to the remote server and executes actions
func runRemoteCommand(user, addr, pass, cmd string) (string, error) {
	config := &ssh.ClientConfig {
		User: user, 
		Auth: []ssh.AuthMethod {
			ssh.Password(pass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout: 10 * time.Second,
	}

	client, err := ssh.Dial("tcp", net.JoinHostPort(addr, "22"), config)
	if err != nil {
		return "", fmt.Errorf("failed to dial: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	var stdoutBuf bytes.Buffer
	// & is for getting the variable's memory address
	// * is for a var that holds a memory address and resolves it (counterpart to &)
	// * in front of a type (i.e. *string) becomes part of the declaration, meaning this var holds a pointer to a string
	session.Stdout = &stdoutBuf
	if err := session.Run(cmd); err !=nil {
		return "", fmt.Errorf("failed to run command: %w", err)
	}

	return stdoutBuf.String(), nil
}

// checkTemps checks for temps being too high and will notify the user
func checkTemps(sensorsOutput string) {
	re := regexp.MustCompile(`(\d+\.\d+)`) // check it for float values
	temperatureValue := re.FindStringSubmatch(sensorsOutput)

	// check if we went over our threshhold
	serverTempThreshold, foundThresholdValue := os.LookupEnv("SERVER_TEMP_THRESHOLD")
	if !foundThresholdValue {
		fmt.Println("SERVER_TEMP_THRESHOLD is not set. Please set in environment variables and restart the program.")
		return
	}
	threshold, err := strconv.ParseFloat(serverTempThreshold, 64)
	if err != nil {
		fmt.Println("Error parsing string to float for threshold, please check environment variable entry:", err)
		return
	}


	convertedTempVal, err := strconv.ParseFloat(temperatureValue[1], 64)
	if err != nil {
		fmt.Println("Error in conversion:",err)
		return
	}
	if convertedTempVal > threshold {
		
			notificationString := "Temps have reached a threshold greater than " + serverTempThreshold + ": Temps are currently at " + temperatureValue[1]
			notification := toast.Notification {
				AppID: "fanControlApp.exe",
				Title: "Temperature Update",
				Message: notificationString,
				Icon: "",
				Actions: []toast.Action{},
			}
		
			err := notification.Push()
			if err != nil {
				log.Fatalf("Error pushing notification: %v", err)
			}
		
			log.Println("Pushed Temp Notification")
		
			time.Sleep(5 * time.Second)
	}

}