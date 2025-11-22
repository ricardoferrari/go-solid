package main

import "fmt"

// Dependency Inversion Principle example
type Relationship int

const (
	Parent Relationship = iota
	Child
	Sibling
)

type Person struct {
	Name string
}

type Info struct {
	from         Person
	relationship Relationship
	to           Person
}

type Relationships struct {
	relations []Info
}

type RelationshipResearch interface {
	FindAllChildrenOf(name string) []Person
}

func (r *Relationships) AddParentAndChild(parent, child Person) {
	r.relations = append(r.relations, Info{from: parent, relationship: Parent, to: child})
	r.relations = append(r.relations, Info{from: child, relationship: Child, to: parent})
}

func (r *Relationships) FindAllChildrenOf(name string) []Person {
	var children []Person
	for _, rel := range r.relations {
		if rel.from.Name == name && rel.relationship == Parent {
			children = append(children, rel.to)
		}
	}
	return children
}

type Research struct {
	browser RelationshipResearch
}

func (r *Research) Investigate() {
	children := r.browser.FindAllChildrenOf("John")
	for _, child := range children {
		fmt.Println("John has a child called", child.Name)
	}
}

func main() {
	parent := Person{Name: "John"}
	child1 := Person{Name: "Chris"}
	child2 := Person{Name: "Matt"}
	relationships := Relationships{}
	relationships.AddParentAndChild(parent, child1)
	relationships.AddParentAndChild(parent, child2)
	research := Research{browser: &relationships}
	research.Investigate()
}
