package main

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func joinWithCommas(parts []string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += ","
		}
		result += part
	}
	return result
}

// функция возвращает флаг, если существует дубликат и массив сообщений вида: повторяется элемент Х на местах m, n
func findDuplicates(positions map[int][]int) (bool, []string) {
	hasDuplicates := false
	var duplicateMessages []string

	for num, posList := range positions {
		if len(posList) > 1 {
			hasDuplicates = true
			// Форматируем список позиций: увеличиваем на 1, чтобы нумерация была с 1
			formattedPositions := make([]string, len(posList))
			for j, pos := range posList {
				formattedPositions[j] = fmt.Sprintf("%d", pos+1)
			}
			duplicateMessages = append(duplicateMessages,
				fmt.Sprintf("повторяется элемент %d на местах %s", num, joinWithCommas(formattedPositions)))
		}
	}

	return hasDuplicates, duplicateMessages
}

func ShiftLeft(elements []int) {
	n := len(elements)
	if n > 1 {
		first := elements[0]
		copy(elements, elements[1:])
		elements[n-1] = first
	}
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Циклический сдвиг влево")

	// Элементы интерфейса
	label := widget.NewLabel("Введите размер массива (n):")
	input := widget.NewEntry()
	input.SetPlaceHolder("Например, 5")

	resultLabel := widget.NewLabel("")
	var n int = 0
	var elements []int
	positions := make(map[int][]int)
	var btn *widget.Button
	btn = widget.NewButton("Ок", func() {
		if n <= 0 {
			val, err := strconv.Atoi(input.Text)
			if err != nil || val <= 0 {
				label.SetText("Ошибка! Введите положительное целое число n:")
				input.SetText("")
				return
			}
			if val == 1 {
				label.SetText("Нельзя переместить единственный элемент, попробуйте другой вариант:")
				input.SetText("")
				return
			}
			n = val
			label.SetText(fmt.Sprintf("Введите %d элементов через пробел:", n))
			input.SetText("")
			input.SetPlaceHolder("1 2 3...")
			return
		}

		// Ввод элементов массива
		strParts := strings.Fields(input.Text)
		if len(strParts) != n {
			label.SetText(fmt.Sprintf("Ошибка! Нужно ровно %d элементов:", n))
			return
		}

		elements = make([]int, n)
		for i, s := range strParts {
			val, err := strconv.Atoi(s)
			if err != nil {
				label.SetText("Ошибка! Используйте только целые числа:")
				return
			}
			positions[val] = append(positions[val], i) // запоминаемпозицию
			elements[i] = val
		}

		hasDuplicates, duplicateMessages := findDuplicates(positions)

		// Выводим сообщения о дубликатах, если они есть
		if hasDuplicates {
			result := ""
			for _, msg := range duplicateMessages {
				result += msg + "\n"
			}
			resultLabel.SetText(result)
		} else {
			// Правило преобразования сдвига, можно заменитьь реализацию по желанию
			ShiftLeft(elements)

			// Вывод результата
			resStr := strings.Trim(fmt.Sprint(elements), "[]")
			resultLabel.SetText("Результат: " + resStr)
		}

		btn.Disable() // Завершаем процесс
	})
	content := container.NewVBox(
		label,
		input,
		btn,
		resultLabel,
	)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(800, 400))
	myWindow.ShowAndRun()
}
