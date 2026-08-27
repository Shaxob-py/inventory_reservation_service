package main

type AAA interface {
	pay()
}

type a struct {
}

type b struct {
}

func (a a) pay() {}

func (b b) pay() {}

func main() {

}
