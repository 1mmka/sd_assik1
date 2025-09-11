package main

import (
	"fmt"
)

type Builder interface {
	SetEngine(engine string) Builder
	SetColor(color string) Builder
	BuildCar() *Car
}

type Car struct {
	Engine string
	Color string
}

type CrossoverBuilder struct {
	car Car
}

func (cc CrossoverBuilder) BuildCar() *Car {
	return &cc.car
}

func (cc *CrossoverBuilder) SetEngine(engine string) Builder {
	cc.car.Engine = engine
	return cc
}

func (cc *CrossoverBuilder) SetColor(color string) Builder {
	cc.car.Color = color
	return cc
}

type Director struct {}

func (d Director) Construct(builder Builder) *Car {
	builder.SetEngine("V6")
	builder.SetColor("Red")
	return builder.BuildCar()
}

func (c *Car) String() string {
    return fmt.Sprintf("Engine: %s, Color: %s", c.Engine, c.Color)
}

func main() {
	director := Director{}
	builder := &CrossoverBuilder{}

	car := director.Construct(builder)
	fmt.Println(car)

	car2 := builder.SetEngine("V8").SetColor("Blue").BuildCar()
	fmt.Println(car2)
}