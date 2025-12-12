package principles

type Walker interface {
	Walk() error
}

type Swimmer interface {
	Swim() error
}

type Flyer interface {
	Fly() error
}

type SuperAnimal interface {
	Walker
	Swimmer
	Flyer
}

type Dog struct{}

func (d *Dog) Walk() error { return nil }
func (d *Dog) Swim() error { return nil }

type Fish struct{}

func (f *Fish) Swim() error { return nil }

type Bird struct{}

func (b *Bird) Walk() error { return nil }
func (b *Bird) Fly() error  { return nil }

type Duck struct{}

func (d *Duck) Walk() error { return nil }
func (d *Duck) Swim() error { return nil }
func (d *Duck) Fly() error  { return nil }

func WalkingRace(w Walker) {
	w.Walk()
}

func SwimmingRace(s Swimmer) {
	s.Swim()
}

func FlyingRace(f Flyer) {
	f.Fly()
}

func Triathlon(sa SuperAnimal) {
	sa.Walk()
	sa.Swim()
	sa.Fly()
}

func RunISP() {
	dog := &Dog{}
	fish := &Fish{}
	bird := &Bird{}
	duck := &Duck{}

	WalkingRace(dog)
	WalkingRace(bird)
	WalkingRace(duck)

	SwimmingRace(dog)
	SwimmingRace(fish)
	SwimmingRace(duck)

	FlyingRace(bird)
	FlyingRace(duck)

	Triathlon(duck)
}
