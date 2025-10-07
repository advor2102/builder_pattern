package main

type Computer struct {
	CPU    string
	GPU    string
	RAM    int
	SSD    int
	Screen string
}

type ComputerBuilder struct {
	cpu    string
	gpu    string
	ram    int
	ssd    int
	screen string
}