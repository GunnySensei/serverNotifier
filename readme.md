# Server Notifier

### Description

This application is a simple program that will use environment variables to connect to a remote linux server and run commands to check various functions. 

It will send a notification if temperatures are higher than the threshold set by the below noted environment variable. 


### Setup

Setup the following environment variables on your system: 

SERVER_USER: username of the user with permissions on the server
SERVER_IP: ip address of the server intended to connect to
SERVER_PASS: password of the user 
SERVER_TEMP_THRESHOLD: float value temperature that is the threshold for sending a notification if it is above this value

### Installation

#### Pre-requisites
Install official Go software

#### Steps to running
Run `go install` which will install the .exe program to the $GODIR location set in environment variables

Run the application which will open a cmd prompt and show logging