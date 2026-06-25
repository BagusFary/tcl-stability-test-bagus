package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	for _, t := range Tasks {
		if t.ID == id {
			return &t
		}
	}
	return nil
}

func AddTask(task models.Task) models.Task {
    newID := 1 

    if len(Tasks) > 0 {
        maxID := Tasks[0].ID
        for _, t := range Tasks {
            if t.ID > maxID {
                maxID = t.ID
            }
        }
        newID = maxID + 1
    }

    task.ID = newID
    Tasks = append(Tasks, task)
    
    return task
}

func UpdateTask(id int, updatedTask models.Task) *models.Task {
    for i, t := range Tasks {
        if t.ID == id {
            Tasks[i].Title = updatedTask.Title
            Tasks[i].Done = updatedTask.Done
            return &Tasks[i]
        }
    }
    return nil
}

func DeleteTask(id int) bool {
    for i, t := range Tasks {
        if t.ID == id {
            Tasks = append(Tasks[:i], Tasks[i+1:]...)
            return true
        }
    }
    return false
}
