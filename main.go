package main

import "fmt"

// создаем функцию которая будет принимать массив и передавать из него значения в канал
func generation(numb [5]int) <-chan int {
	// создаем канал который мы будем возвращать из функции
	ch1 := make(chan int)

	// проходимся по массиву через range и отправляем считанные значения в ранее созданный канал
	go func() {
		for _, v := range numb {
			ch1 <- v
		}
		// после записи закрываем
		close(ch1)
	}()

	return ch1
}

// создаем функцию которая будет принимать канал на чтение и также возвращать другой канал тоже на чтение
func multiply(ch1 <-chan int) <-chan int {
	ch2 := make(chan int)

	// внутри проходимся по переданному в аргументы функуции каналу
	go func() {
		for v := range ch1 {
			// умножаем считанные значения
			v *= 2
			// и отправляем во второй канал
			ch2 <- v
		}
		close(ch2)
	}()

	return ch2
}

// в main создаем массив из 5 чисел
func main() {
	arrayInt := [5]int{2, 4, 6, 8, 10}

	// присваиваем переменным ранее созданные функции
	chGen := generation(arrayInt)
	chMult := multiply(chGen)

	// и с помощью range выводим значения на консоль
	for v := range chMult {
		fmt.Println(v)
	}

}
