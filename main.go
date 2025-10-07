package main

import "fmt"

//
// === PRODUCT ===
//

// Computer is the complex object that we want to build step by step.
// It has several optional fields that can be set independently.
type Computer struct {
	CPU    string
	GPU    string
	RAM    int
	SSD    int
	Screen string
}

//
// === BUILDER ===
//

// ComputerBuilder is responsible for constructing a Computer object.
// Instead of passing many parameters into a constructor,
// we can set them gradually using chained method calls.
type ComputerBuilder struct {
	computer Computer
}

// SetCPU sets the CPU type.
// Returns *ComputerBuilder to allow method chaining.
func (b *ComputerBuilder) SetCPU(cpu string) *ComputerBuilder {
	b.computer.CPU = cpu
	return b
}

// SetGPU sets the GPU type.
func (b *ComputerBuilder) SetGPU(gpu string) *ComputerBuilder {
	b.computer.GPU = gpu
	return b
}

// SetRAM sets the RAM size.
func (b *ComputerBuilder) SetRAM(ram int) *ComputerBuilder {
	b.computer.RAM = ram
	return b
}

// SetSSD sets the SSD storage size.
func (b *ComputerBuilder) SetSSD(ssd int) *ComputerBuilder {
	b.computer.RAM = ssd
	return b
}

// SetScreen sets the screen type.
func (b *ComputerBuilder) SetScreen(screen string) *ComputerBuilder {
	b.computer.Screen = screen
	return b
}

// Build creates and returns the final Computer object
// using the values stored in the builder.
func (b *ComputerBuilder) Build() *Computer {
	return &Computer{
		CPU:    b.computer.CPU,
		GPU:    b.computer.GPU,
		RAM:    b.computer.RAM,
		SSD:    b.computer.SSD,
		Screen: b.computer.Screen,
	}
}

//
// === USAGE EXAMPLE ===
//

func main() {
	// Create a new builder instance.
	builder := &ComputerBuilder{}

	// Step-by-step build of a gaming PC.
	// Each Set... method returns *ComputerBuilder, allowing us to chain calls.
	gamingPC := builder.
		SetCPU("Intel Core i9").
		SetGPU("NVIDIA RTX 4080").
		SetRAM(32).
		SetSSD(2000).
		SetScreen("4K OLED").
		Build() // ← Creates the final Computer object

	// Build another computer, e.g., an office PC.
	officePC := builder.
		SetCPU("Intel Core i5").
		SetGPU("Integrated").
		SetRAM(16).
		SetSSD(512).
		SetScreen("FullHD").
		Build()

	// Print out the resulting objects.
	fmt.Printf("Gaming PC: %+v\n", gamingPC)
	fmt.Printf("Office PC: %+v\n", officePC)
}
