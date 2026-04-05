package main

import (
	"time"
	"fmt"
)

type Partition struct {
	Name string
	Version string
	Active bool
}

type SlotManager struct {
	A Partition
	B Partition
}

func (sm *SlotManager) ApplyUpdate(newVersion string) {
	var act, inact *Partition
	if sm.A.Active {
		act = &sm.A
		inact = &sm.B
	} else {
		act = &sm.B
		inact = &sm.A
	}
	//sleep
	time.Sleep(time.Millisecond * 200)
	//write
	fmt.Printf("writing %s to %s\n", newVersion, inact.Name)
	inact.Version = newVersion
	//swap
	act.Active = false
	inact.Active = true
	fmt.Printf("swap complete: now booting from %s\n", inact.Name)
}

func (sm *SlotManager) Rollback() {
	sm.A.Active = !sm.A.Active
	sm.B.Active = !sm.B.Active
}

func main() {
	sm := SlotManager{
		A: Partition{
			Name: "A",
			Version: "v1",
			Active: true,
		},
		B: Partition{
			Name: "B",
			Version: "v1",
			Active: false,
		},
	}
	sm.ApplyUpdate("v2")
	sm.ApplyUpdate("v3")
	sm.Rollback()
	if sm.A.Active {
		fmt.Println(sm.A.Name)
	} else {
		fmt.Println(sm.B.Name)
	}
}