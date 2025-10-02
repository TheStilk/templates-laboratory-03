// Package worker
package worker

import (
	"fmt"
)

type IWorker interface {
	Work()
}

type IEater interface {
	Eat()
}

type ISleeper interface {
	Sleep()
}

type (
	HumanWorker struct{}
	RobotWorker struct{}
)

func (h *HumanWorker) Work() { fmt.Println("Human is working") }

func (h *HumanWorker) Eat() { fmt.Println("Human is eating") }

func (h *HumanWorker) Sleep() { fmt.Println("Human is sleeping") }

func (r *RobotWorker) Work() { fmt.Println("Robot is working") }
