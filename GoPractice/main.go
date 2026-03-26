package main

import("fmt")

type Student struct{
	Name string
	Age int
}

type Manager struct{
	students []Student
}

func(m *Manager) AddStudent(name string, age int){
	m.students = append(m.students, Student{name,age})
}

func(m * Manager) ShowAll(){
	for _, s := range m.students{
		fmt.Println(s.Name, s.Age)
	}

}

func(m * Manager) FindByName(name string){
	for _, s := range m.students{
		if s.Name == name{
			fmt.Println("найден", s.Name, s.Age)
			return
		}
	}
	fmt.Println("не найден")
}
func(m * Manager) Delete(name string){
	for i, s := range m.students{
		if s.Name == name{
			m.students = append(m.students[:i], m.students[i+1:]...)
			return
		}
	}
}

func main(){
	m := Manager{}
	for{
		var choice int
		fmt.Println("1.Добавить 2.Показать 3.Найти 4.Удалить 0.Выход")
		fmt.Scan(&choice)

		switch choice{
		case 1:
			var name string
			var age int
			fmt.Scan(&name,age)
		case 2:
			m.ShowAll()
		case 3:
			var name string
			fmt.Scan(&name)
			m.FindByName(name)
		case 4:
			var name string
			fmt.Scan(&name)
			m.Delete(name)
		case 0:
			return
		}
	}
}