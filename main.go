package main

import (
	"fmt"
)

type CarInterface interface {
	SetEngine(engine string) CarInterface
	SetColor(color string) CarInterface
	BuildCar() Car
}

type Car struct {
	Engine string
	Color string
}

type CrossoverCar struct {
	car Car
}

func (cc CrossoverCar) BuildCar() Car {
	return cc.car
}

func (cc *CrossoverCar) SetEngine(engine string) CarInterface {
	cc.car.Engine = engine
	return cc
}

func (cc *CrossoverCar) SetColor(color string) CarInterface {
	cc.car.Color = color
	return cc
}

type CarDirector struct {}

func (d CarDirector) Construct(builder CarInterface) Car {
	builder.SetEngine("V6")
	builder.SetColor("Red")
	return builder.BuildCar()
}

func (c Car) String() string {
    return fmt.Sprintf("Engine: %s, Color: %s", c.Engine, c.Color)
}

func main() {
	director := CarDirector{}
	builder := &CrossoverCar{}

	car := director.Construct(builder)
	fmt.Println(car)

	car2 := builder.SetEngine("V8").SetColor("Blue").BuildCar()
	fmt.Println(car2)
}