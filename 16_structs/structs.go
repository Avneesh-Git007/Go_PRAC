package main

import (
	"fmt"
	"time"
)

// we create struct
type order struct {
	id       string
	amount   float32
	status   string
	createAt time.Time // nanosecond precision

}

// receiver type
func (o *order) changestatus(status string) {
	o.status = status
}

func (o order) getamount() float32 {
	return o.amount
}

// / how we make CONSTRUCTOR
func neworder(id string, amount float32, status string) *order {
	//inital setup goes here...

	Myorder := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &Myorder
}

func main() {
	Myorder := order{
		id:       "1",
		amount:   300.99,
		status:   "Received",
		createAt: time.Now(),
	}

	Myorder2 := order{
		id:       "2",
		amount:   500.99,
		status:   "pending",
		createAt: time.Now(),
	}

	fmt.Println(Myorder2)

	// if we want to assign any value after struct like this
	//Myorder.createAt=time.Now()
	Myorder.status = "paid"

	fmt.Println(Myorder)

	Myorder.changestatus("selling")
	fmt.Println(Myorder)

	fmt.Println(Myorder.getamount())

	myorder := neworder("1", 45.99, "received")
	fmt.Println(myorder)
	fmt.Println(myorder.getamount())

}
