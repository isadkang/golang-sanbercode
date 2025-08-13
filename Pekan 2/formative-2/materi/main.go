package main

import (
	"fmt"
	"strings"
)

// 1. Deklarasi Struct
type student struct {
	name  string
	grade int
}

// 4. Embedded Struct
type person struct {
	name string
	age  int
}

type studentWithPerson struct {
	grade  int
	person // embedded struct
}

// Method untuk struct student
func (s student) sayHello() {
	fmt.Println("Halo", s.name)
}

// Method untuk struct student dengan person
func (s studentWithPerson) introduce() {
	fmt.Printf("Hi, saya %s, umur %d, kelas %d\n", s.name, s.age, s.grade)
}

// Method dengan manipulasi string
func (s student) shoutName() {
	fmt.Println(strings.ToUpper(s.name))
}

func main() {
	// 2. Penerapan Struct
	fmt.Println("== Penerapan Struct ==")
	var john student
	john.name = "John Doe"
	john.grade = 2
	fmt.Println("name  :", john.name)
	fmt.Println("grade :", john.grade)

	// 3. Struct Literals
	fmt.Println("\n== Struct Literals ==")
	var wick = student{}
	wick.name = "Wick"
	wick.grade = 2

	var doe = student{"Doe", 3}
	var jack = student{name: "Jack", grade: 4}

	fmt.Println("student 1:", wick.name)
	fmt.Println("student 2:", doe.name)
	fmt.Println("student 3:", jack.name)

	// 4. Embedded Struct
	fmt.Println("\n== Embedded Struct ==")
	var stud1 = studentWithPerson{}
	stud1.name = "John"
	stud1.age = 21
	stud1.grade = 2

	fmt.Println("name  :", stud1.name)
	fmt.Println("age   :", stud1.age)
	fmt.Println("grade :", stud1.grade)

	var doePerson = person{name: "Doe", age: 21}
	var stud2 = studentWithPerson{person: doePerson, grade: 3}
	fmt.Println("name  :", stud2.name)
	fmt.Println("age   :", stud2.age)
	fmt.Println("grade :", stud2.grade)

	// 5. Anonymous Struct
	fmt.Println("\n== Anonymous Struct ==")
	var anon1 = struct {
		person
		grade int
	}{}
	anon1.person = person{"Wick", 21}
	anon1.grade = 2
	fmt.Println("name  :", anon1.person.name)
	fmt.Println("age   :", anon1.person.age)
	fmt.Println("grade :", anon1.grade)

	var anon2 = struct {
		person
		grade int
	}{
		person: person{"Jack", 25},
		grade:  3,
	}
	fmt.Println("name  :", anon2.person.name)
	fmt.Println("age   :", anon2.person.age)
	fmt.Println("grade :", anon2.grade)

	// 6. Nested Struct
	fmt.Println("\n== Nested Struct ==")
	type nestedStudent struct {
		person struct {
			name string
			age  int
		}
		grade int
	}

	var nested nestedStudent
	nested.person.name = "Nested John"
	nested.person.age = 30
	nested.grade = 5
	fmt.Println("name  :", nested.person.name)
	fmt.Println("age   :", nested.person.age)
	fmt.Println("grade :", nested.grade)

	// === Method Experiments ===
	fmt.Println("\n== Method Experiments ==")
	var mStudent = student{"Icad", 10}
	mStudent.sayHello()
	mStudent.shoutName()

	var mStudWithPerson = studentWithPerson{
		person: person{name: "Mars", age: 18},
		grade:  12,
	}
	mStudWithPerson.introduce()
}
