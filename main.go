package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
)

func main() {
	// Задача 1: Определить в коде переменные:
	// 1. Целочисленного типа
	// 2. Вещественного типа
	// 3. Логического типа
	// 4. Строкового типа
	// 5. Пустого типа
	// 6. Задайте указатели на все перечисленные типы.
	// Вывести их типы (надо погуглить).
	var num int = 42
	var numFloat float64 = 3.14
	var flag bool = true
	var str string = "hello"
	var empty interface{}

	var pInt *int = &num
	var pFloat *float64 = &numFloat
	var pBool *bool = &flag
	var pStr *string = &str
	var pEmpty *interface{} = &empty

	fmt.Println(reflect.TypeOf(num))
	fmt.Println(reflect.TypeOf(numFloat))
	fmt.Println(reflect.TypeOf(flag))
	fmt.Println(reflect.TypeOf(str))
	fmt.Println(reflect.TypeOf(empty))
	fmt.Println(reflect.TypeOf(pInt))
	fmt.Println(reflect.TypeOf(pFloat))
	fmt.Println(reflect.TypeOf(pBool))
	fmt.Println(reflect.TypeOf(pStr))
	fmt.Println(reflect.TypeOf(pEmpty))

	// Задача 2: Преобразуйте переменную age и foo в число
	// var := "23"
	// foo := "23abc"
	//
	// Преобразуйте переменную age в Boolean
	// age := "123abc"
	//
	// Преобразуйте переменную flag в Boolean
	// flag := 1
	//
	// Преобразуйте значение в Boolean
	// str_one := "Privet"
	// str_two := ""
	//
	// Преобразуйте значение 0 и 1 в Boolean
	//
	// Преобразуйте false в строку
	var ageVar = "23"
	foo := "23abc"

	ageInt, _ := strconv.Atoi(ageVar)
	fmt.Println(ageInt)

	fooInt, err := strconv.Atoi(foo)
	fmt.Println(fooInt, err)

	ageStr := "123abc"
	ageBool, _ := strconv.ParseBool(ageStr)
	fmt.Println(ageBool)

	flagInt := 1
	flagBool := flagInt != 0
	fmt.Println(flagBool)

	strOne := "Privet"
	strTwo := ""
	boolOne := strOne != ""
	boolTwo := strTwo != ""
	fmt.Println(boolOne, boolTwo)

	var zero int = 0
	var one int = 1
	boolZero := zero != 0
	boolOneVal := one != 0
	fmt.Println(boolZero, boolOneVal)

	falseStr := strconv.FormatBool(false)
	fmt.Println(falseStr)

	// Задача 3: Данные две переменные:
	// age := 36.6
	// temperature := 25
	// Нужно обменять значения переменных местами. В итого age
	// должен равнятся 25 а temperature – 36.6
	age := 36.6
	temperature := 25.0
	age, temperature = temperature, age
	fmt.Println(age, temperature)

	// Задача 4: Заданы три числа в переменных x, y, z.
	// Напечатать наибольшее из этих чисел.
	// Пример:
	// x := 10
	// y := 15
	// z := 2
	// Ответ:
	// Наибольшее число 15
	//
	// Пример:
	// x := 77
	// y := 9
	// z := 130
	// Ответ:
	// Наибольшее число 130
	//
	// Задачу решить без функций max и прочих.
	// Значение переменных может меняться
	x := 10
	y := 15
	z := 2
	max := x
	if y > max {
		max = y
	}
	if z > max {
		max = z
	}
	fmt.Println("Наибольшее число", max)

	// Задача 5: Написать программу, которая считывает два числа и выводит их сумму, разность, частное, произведение,
	// результат целочисленного деления, результат деления с остатком, результат возведения в степень.
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите первое число: ")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)
	num1, _ := strconv.ParseFloat(input1, 64)

	fmt.Print("Введите второе число: ")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)
	num2, _ := strconv.ParseFloat(input2, 64)

	fmt.Println("Сумма:", num1+num2)
	fmt.Println("Разность:", num1-num2)
	fmt.Println("Частное:", num1/num2)
	fmt.Println("Произведение:", num1*num2)
	fmt.Println("Целочисленное деление:", int(num1)/int(num2))
	fmt.Println("Деление с остатком:", int(num1)%int(num2))
	fmt.Println("Возведение в степень:", math.Pow(num1, num2))

	// Задача 6: Дана сторона квадрата a. Найти его площадь S = a²
	// Примечание: сторону квадрата получаем через консольный ввод.
	fmt.Print("Введите сторону квадрата: ")
	inputSide, _ := reader.ReadString('\n')
	inputSide = strings.TrimSpace(inputSide)
	side, _ := strconv.ParseFloat(inputSide, 64)
	area := side * side
	fmt.Println("Площадь квадрата:", area)

	// Задача 7: Даны три точки A , B , C на числовой оси. Найти длины отрезков AC и BC и их сумму.
	// Примечание: все точки получаем через консольный ввод.
	fmt.Print("Введите точку A: ")
	inputA, _ := reader.ReadString('\n')
	inputA = strings.TrimSpace(inputA)
	a, _ := strconv.ParseFloat(inputA, 64)

	fmt.Print("Введите точку B: ")
	inputB, _ := reader.ReadString('\n')
	inputB = strings.TrimSpace(inputB)
	b, _ := strconv.ParseFloat(inputB, 64)

	fmt.Print("Введите точку C: ")
	inputC, _ := reader.ReadString('\n')
	inputC = strings.TrimSpace(inputC)
	c, _ := strconv.ParseFloat(inputC, 64)

	ac := math.Abs(c - a)
	bc := math.Abs(c - b)
	sum := ac + bc
	fmt.Println("Длина AC:", ac)
	fmt.Println("Длина BC:", bc)
	fmt.Println("Сумма:", sum)

	// Задача 8: Проверить истинность высказывания:
	// "Данное четырехзначное число читается одинаково слева направо и справа налево".
	fmt.Print("Введите четырехзначное число: ")
	inputNum, _ := reader.ReadString('\n')
	inputNum = strings.TrimSpace(inputNum)
	number, _ := strconv.Atoi(inputNum)
	digit1 := number / 1000
	digit2 := (number / 100) % 10
	digit3 := (number / 10) % 10
	digit4 := number % 10
	isPalindrome := digit1 == digit4 && digit2 == digit3
	fmt.Println(isPalindrome)

	// Задача 9: Решить линейное уравнение A·x + B = 0, заданное своими коэффициентами A и B (коэффициент A не равен 0).
	// Примечание: коэффициенты получаем через консольный ввод.
	fmt.Print("Введите коэффициент A: ")
	inputA1, _ := reader.ReadString('\n')
	inputA1 = strings.TrimSpace(inputA1)
	coefA, _ := strconv.ParseFloat(inputA1, 64)

	fmt.Print("Введите коэффициент B: ")
	inputB1, _ := reader.ReadString('\n')
	inputB1 = strings.TrimSpace(inputB1)
	coefB, _ := strconv.ParseFloat(inputB1, 64)

	x1 := -coefB / coefA
	fmt.Println("x =", x1)

	// Задача 10.1: Дано целое число A. Проверить истинность высказывания: «Число A является четным».
	// Задача 10.2: Дано целое число A. Проверить истинность высказывания: «Число A является нечетным».
	// Примечание: В задании требуется вывести логическое значение true, если выражение
	// для введеных исходных данных является истинным, и значение false в противном случае.
	fmt.Print("Введите число A: ")
	inputNumA, _ := reader.ReadString('\n')
	inputNumA = strings.TrimSpace(inputNumA)
	numberA, _ := strconv.Atoi(inputNumA)
	isEven := numberA%2 == 0
	isOdd := numberA%2 != 0
	fmt.Println("Число A является четным:", isEven)
	fmt.Println("Число A является нечетным:", isOdd)
}
