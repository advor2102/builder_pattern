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

func (b *ComputerBuilder) SetCPU(cpu string) *ComputerBuilder {
	b.cpu = cpu
	return b
}

func (b *ComputerBuilder) SetGPU(gpu string) *ComputerBuilder {
	b.gpu = gpu
	return b
}

func (b *ComputerBuilder) SetRAM(ram int) *ComputerBuilder {
	b.ram = ram
	return b
}

func (b *ComputerBuilder) SetSSD(ssd int) *ComputerBuilder {
	b.ssd = ssd
	return b
}

func (b *ComputerBuilder) SetScreen(screen string) *ComputerBuilder {
	b.screen = screen
	return b
}

func (b *ComputerBuilder) Build() *Computer {
	return &Computer{
		CPU:    b.cpu,
		GPU:    b.gpu,
		RAM:    b.ram,
		SSD:    b.ssd,
		Screen: b.screen,
	}
}