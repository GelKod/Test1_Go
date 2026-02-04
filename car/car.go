package car

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func Lern() {
	name := "Go"
	language, version := "Go", 1.21
	fmt.Println(name + " " + language + " " + strconv.FormatFloat(version, 'f', 2, 64))
	//var db strings.Builder

	fmt.Println("foo" != "bar")

	fmt.Println(FilterString("If I look forward I win", 'i'))
	fmt.Println(FilterString("If I look forward I win", 'O'))
	fmt.Println(FilterString("Hexlet", 'e'))
	fmt.Println(FilterString("Hello", 'x')) // Символ отсутствует
	fmt.Println(FilterString("", 'a'))

	utf8.RuneCountInString("хекслет")

	user := NewUser()
	fmt.Println(user.Name)

	//int->uint
	var i int = 10
	var u uint = uint(i) // допустимо: явное преобразование
	fmt.Println(u)

	//bool->string
	var flag bool = true
	s := fmt.Sprintf("%v", flag)
	fmt.Println(s) // "true"

	//string->int
	s = "42"
	i, err := strconv.Atoi(s)
	if err == nil {
		fmt.Println(i) // => 42
	}

	//int->string
	i = 65
	fmt.Println(strconv.Itoa(i)) // => "65"

	//float->int
	var f float64 = 3.9
	i = int(f)
	fmt.Println(i) // => 3

	//int->float
	i = 10
	f = float64(i)
	fmt.Println(f) // => 10

	//float->string
	f = 2.01
	s = strconv.FormatFloat(f, 'f', 2, 64)
	fmt.Println(s)

	//Вывод в одну строку
	fmt.Println(BuildProfile("Suka", 5, 5.2))

	//Метод с правильно обработкой ошибки
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Результат:", result)

	//Немедленный вызов анонимной функции
	result1 := func(x int, y int) int {
		return x + y
	}(3, 4)

	fmt.Println(result1) // 7

	//Захват внешних переменных (замыкание)
	suffix := "!"

	exclaim := func(text string) string {
		return text + suffix
	}

	fmt.Println(exclaim("Hello")) // Hello!

	//Сортировка с анонимной функцией
	words := []string{"go", "hexlet", "code"}

	sort.Slice(words, func(i, j int) bool {
		return len(words[i]) < len(words[j])
	})

	fmt.Println(words) // [go code hexlet]

	//Функции, возвращающие другие функции
	double := MakeMultiplier(2)
	triple := MakeMultiplier(3)

	fmt.Println(double(4)) // => 8
	fmt.Println(triple(4)) // => 12

	nums := [5]int{}
	nums1 := [5]int{1, 2}
	nums2 := [...]int{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Println(nums, len(nums), nums1, len(nums1), nums2, len(nums2))

	//СУКА СВЕРХУ МАССИВЫ А ЭТО БЛЯТЬ СРЕЗ... ЕБУЧИЙ В РОТ ТОЖЕ САМОЕ ЖЕ
	var nums3 []int
	nums4 := []int{1, 2, 3}
	fmt.Println(nums3)

	buffer := make([]int, 0, 1000) // длина 0, вместимость 1000
	fmt.Println(len(buffer))       // => 0
	fmt.Println(cap(buffer))

	nums3 = append(nums3, 3)
	fmt.Println(nums3)

	nums3 = append(nums3, nums4...)
	fmt.Println(nums3)

	//ВИДЫ СОЗДАНИЯ СРЕЗОВ
	s1 := make([]int, 0, 10)
	s2 := make([]int, 5)
	var s3 []int
	s4 := []int{1, 2, 3}
	fmt.Println(s1, s2, s3, s4)

	a := []int{1, 2, 3}
	l := modifySlice(a)
	fmt.Println(a, l)
	a2 := make([]int, 0, 100)
	a2 = append(a2, a...)
	a2 = append(a2, 2)
	i = 0
	for v := range a2 {
		i += a2[v]
	}
	fmt.Println(i, a2, len(a2), cap(a2))
}
func modifySlice(nums []int) []int {
	nums = append(nums, 4) //АХУЕТЬ ОН ПРЕДОТВРАЩАЕТ ВЫХОД ЗНАЧЕНИЙ В ОСНОВНЫЙ СРЕЗ... СУКА ПРОСТО КАКАЯ ТО ПИЗДА. т.е. с ним [1 2 3] [2 1 0 4] без него [2 1 0] [2 1 0]
	nums[0] = 2
	nums[1] = 1
	nums[2] = 0
	return nums
}
func MakeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

type User struct {
	Name string
	Age  int
}

func NewUser() *User {
	u := User{Name: "Charlie", Age: 40}
	return &u
}

func FilterString(a string, b rune) string {
	var db strings.Builder
	for _, symbol := range a {
		if unicode.ToLower(symbol) != b {
			db.WriteRune(symbol)
		}
	}
	return db.String()
}

func Double(a int) int {
	return a * a
}

func BuildProfile(name string, age int, rating float64) string {
	return fmt.Sprintf("Name: %s, Age: %s, Rating: %s", name, strconv.Itoa(age), strconv.FormatFloat(rating, 'f', 2, 64))
}

func BuildProfile2(name string, age int, rating float64) string {
	return fmt.Sprintf("Name: %s, Age: %v, Rating: %v", name, age, rating)
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("ошибка деления %v / %v: делитель равен нулю", a, b)
	}
	return a / b, nil
}

func GetFileExtension(filename string) (string, error) {
	var i int
	for _, symbol := range filename {
		if symbol == '.' {
			i++
			break
		}
	}
	if i != len(filename) {
		return "Расширение файла: " + filename[i:], nil
	} else {
		return "", fmt.Errorf("Ошибка: файл '%s' не имеет расширения", filename)
	}
}
