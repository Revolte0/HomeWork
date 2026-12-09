package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
	"todo/internal/events"
	"todo/internal/storage"
	"todo/internal/task"
)

var tasks []*task.Task

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	store := storage.NewMemoryStorage()

	eventCh := make(chan events.Event, 10)
	jobs := make(chan *task.Task, 10)
	results := make(chan *task.Task, 10)
	inputCh := make(chan string)

	go func() {
		for scanner.Scan() {
			inputCh <- scanner.Text()
		}
	}()

	for i := 1; i <= 3; i++ {
		go func(workerID int) {
			for t := range jobs {

				sleepTime := time.Duration(rand.Intn(3)+1) * time.Second
				time.Sleep(sleepTime)

				t.SetStatus(task.StatusDone)
				store.Update(t)

				results <- t
			}
		}(i)
	}

	fmt.Println("=== Менеджер задач ===")
	printMenu()

	for {
		select {
		case ev := <-eventCh:
			fmt.Printf("[СОБЫТИЕ] %s: ID задачи %d\n", ev.Type, ev.TaskID)

		case res := <-results:
			fmt.Printf("[ВОРКЕР] Задача %d успешно обработана (статус: %s)\n", res.ID(), res.Status())

		case cmd := <-inputCh:
			switch cmd {
			case "1":
				PrintAll(store)
			case "2":
				fmt.Print("Введите статус (new, in_progress, done): ")
				statusInput := <-inputCh
				PrintByStatus(store, statusInput)
			case "3":
				fmt.Print("Введите название: ")
				title := <-inputCh
				fmt.Print("Введите описание: ")
				desc := <-inputCh
				newTask, err := task.NewTask(title, desc)
				if err == nil {
					store.Add(newTask)

					eventCh <- events.Event{Type: "created", TaskID: newTask.ID()}
					fmt.Println("Задача добавлена!")
				} else {
					fmt.Println("Ошибка:", err)
				}
			case "4":
				fmt.Print("Введите ID задачи для изменения статуса: ")
				idStr := <-inputCh
				fmt.Print("Введите новый статус: ")
				st := <-inputCh
				id, _ := strconv.Atoi(idStr)
				t, err := store.GetByID(id)
				if err == nil {
					t.SetStatus(task.Status(st))
					store.Update(t)

					eventCh <- events.Event{Type: "updated", TaskID: t.ID()}
					fmt.Println("Статус обновлен!")
				} else {
					fmt.Println("Ошибка:", err)
				}
			case "5":
				fmt.Print("Введите ID для удаления: ")
				idStr := <-inputCh
				id, _ := strconv.Atoi(idStr)
				err := store.Delete(id)
				if err == nil {

					eventCh <- events.Event{Type: "deleted", TaskID: id}
					fmt.Println("Задача удалена!")
				} else {
					fmt.Println("Ошибка:", err)
				}
			case "6":

				tasksToProcess := store.FilterByStatus(task.StatusNew)
				if len(tasksToProcess) == 0 {
					fmt.Println("Нет новых задач для обработки")
				} else {
					go func() {
						for _, t := range tasksToProcess {
							jobs <- t
						}
					}()
					fmt.Printf("Отправлено %d задач на обработку.\n", len(tasksToProcess))
				}
			case "7":
				fmt.Println("Выход...")
				return
			default:
				fmt.Println("Неизвестная команда")
			}
			fmt.Print("Выберите пункт: ")
		}
	}
}

func printMenu() {
	fmt.Println("1 - Показать все задачи")
	fmt.Println("2 - Фильтр по статусу")
	fmt.Println("3 - Добавить задачу")
	fmt.Println("4 - Изменить статус")
	fmt.Println("5 - Удалить задачу")
	fmt.Println("6 - Обработать все новые задачи (воркеры)")
	fmt.Println("7 - Выйти")
	fmt.Print("Выберите пункт: ")
}

func AddTask(scanner *bufio.Scanner, store *storage.MemoryStorage, eventCh chan events.Event) {
	for {
		fmt.Print("Введите название: ")
		if !scanner.Scan() {
			return
		}
		title := scanner.Text()

		fmt.Print("Введите описание: ")
		if !scanner.Scan() {
			return
		}
		description := scanner.Text()

		newTask, err := task.NewTask(title, description)
		if err != nil {
			fmt.Println("Ошибка:", err)
			continue
		}

		err = store.Add(newTask)
		if err != nil {
			fmt.Println("Ошибка при добавлении:", err)
			continue
		}
		fmt.Println("Задача успешно добавлена!")
		eventCh <- events.Event{Type: "created", TaskID: newTask.ID()}
		break
	}
}

func ChangeStatus(scanner *bufio.Scanner, store *storage.MemoryStorage) {
	fmt.Print("Введите ID задачи: ")
	if !scanner.Scan() {
		return
	}
	idStr := scanner.Text()

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Ошибка: ID должен быть числом")
		return
	}

	fmt.Print("Введите новый статус: ")
	if !scanner.Scan() {
		return
	}
	newStatus := scanner.Text()

	if newStatus != "new" && newStatus != "in_progress" && newStatus != "done" {
		fmt.Println("Ошибка: недопустимый статус. Допустимые: new, in_progress, done")
		return
	}

	t, err := store.GetByID(id)
	if err != nil {
		fmt.Println("Задача не найдена")
		return
	}
	t.SetStatus(task.Status(newStatus))
	fmt.Println("Статус обновлён!")
}

func PrintAll(store *storage.MemoryStorage) {
	for _, t := range store.GetAll() {
		fmt.Println(t)
	}

}

func PrintByStatus(store *storage.MemoryStorage, status string) {
	filtered := store.FilterByStatus(task.Status(status))
	for _, t := range filtered {
		fmt.Println(t)
	}
}
