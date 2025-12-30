package main

import "fmt" 
// import "time"

type User struct{
	Name string
	Age int 
}

func(u User) IsAdult bool{
	return u.Age >= 18
}


func main(){
	a := 10
	b := 3 

	fmt.Println("a+b", a+b)
	fmt.Println("a-b", a-b)
	fmt.Println("a*b", a*b)
	fmt.Println("a/b", a/b)
	fmt.Println("a%b", a%b)


	fmt.Println("---------------------------------------------------------")

	var x int = 10 
	var y float64 = 3.5

	fmt.Println("x*y (x-> int, y->float)", float64(x)*y)
	fmt.Println("---------------------------------------------------------")

	arr := [3]int{1,2,3} // array 
	slice := []int{1,2,3} // slices (like python lists)

	slice = append(slice, 4)

	fmt.Println(arr)
	fmt.Println(slice)

	ages := map[string]int{
		"Alice" : 30, 
		"Bob" : 25,
	}

	age, exists := ages["Ayush"]
	fmt.Println(age, exists)

	fmt.Println("Age of Bob", ages["Bob"])

	fmt.Println("---------------------------------------------------------")


	q, err := div(10, 2)

	if err != nil{
		panic(err)
	}
	fmt.Println(q)

/*
	go func() {
		panic("boom")
	}()
	time.Sleep(time.Second)
*/

}




func div(a, b int) (int, error){
	if b==0{
		return 0, fmt.Errorf("Can't divide by zero :( \nSorry Bro...")
	}

	return a/b, nil
}


