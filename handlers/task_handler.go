package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
    var task models.Task

    if err := c.BodyParser(&task); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    task = store.AddTask(task)

    return c.Status(201).JSON(task)
}

func UpdateTask(c *fiber.Ctx) error {
    idParam := c.Params("id")

    id, err := strconv.Atoi(idParam)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid ID format",
        })
    }

    var taskInput models.Task
    if err := c.BodyParser(&taskInput); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    updatedTask := store.UpdateTask(id, taskInput)
    
    if updatedTask == nil {
        return c.Status(404).JSON(fiber.Map{
            "error": "Task not found",
        })
    }

    return c.Status(200).JSON(updatedTask)
}

func DeleteTask(c *fiber.Ctx) error {
    idParam := c.Params("id")

    id, err := strconv.Atoi(idParam)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid ID format",
        })
    }

    success := store.DeleteTask(id)
    
    if !success {
        return c.Status(404).JSON(fiber.Map{
            "error": "Task not found",
        })
    }

    return c.Status(200).JSON(fiber.Map{
        "message": "Task deleted successfully",
    })
}
