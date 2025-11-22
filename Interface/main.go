package main

// This code demonstrates the Interface Segregation Principle by defining separate interfaces
// for printing and scanning functionalities. A MultiFunctionDevice interface combines both,
// and a Photocopier struct implements this interface by delegating to individual Printer and Scanner structs.

import "fmt"

type Document struct {
	Title   string
	Content string
}

type Printable interface {
	Print(d Document)
}

type Printer struct{}

type Scannable interface {
	Scan(d Document)
}

type Scanner struct{}

func (s Scanner) Scan(d Document) {
	fmt.Println("Scanning document:", d.Title)
}

func (p Printer) Print(d Document) {
	fmt.Println("Printing document:", d.Title)
	fmt.Println(d.Content)
}

type MultiFunctionDevice interface {
	Printable
	Scannable
}

type Photocopier struct {
	printer Printer
	scanner Scanner
}

func (p Photocopier) Print(d Document) {
	p.printer.Print(d)
}
func (p Photocopier) Scan(d Document) {
	p.scanner.Scan(d)
}

func main() {
	// Example usage
	var photocopier MultiFunctionDevice = Photocopier{}
	doc1 := Document{Title: "Sample Document 1", Content: "This is a sample document."}
	doc2 := Document{Title: "Sample Document 2", Content: "This is a sample document."}
	photocopier.Print(doc1)
	photocopier.Scan(doc2)
}
