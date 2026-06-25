# Task Manager API - Stability Test

My name is Bagus Fary Ananta and this is my submission for the Fullstack Developer Internship technical test. I have fixed some existing bugs in the provided Go repository and added a new endpoint to improve the API.

## Issues Found & Fixes Implemented

**1. ID not auto-incrementing (POST `/tasks`)**
* **The Issue:** When creating a new task, the ID was always `0` because there was no auto-increment logic. Also, sending bad JSON data didn't return a proper error.
* **The Fix:** I updated the `AddTask` function in the store to find the highest existing ID and add 1 to it. I also added a `400 Bad Request` status for invalid JSON and `201 Created` when a task is successfully added.

**2. Delete logic bug (DELETE `/tasks/:id`)**
* **The Issue:** The delete loop didn't stop even after the task was found and deleted. Also, the API always returned a success message (`200 OK`) even if the ID didn't exist in the store.
* **The Fix:** I modified the `DeleteTask` function to break the loop and return a boolean once the task is deleted. In the handler, I added a `404 Not Found` response if the task isn't in the database, and `400` if the ID format is wrong.

## Improvement Added

**Added an Update Endpoint (PUT `/tasks/:id`)**
* **What I did:** I added a new feature to edit an existing task.
* **Why:** A Task Manager application needs a way to update the task status (for example, changing `done` from `false` to `true`). 
* **How:** I created an `UpdateTask` function in the store to modify the `title` and `done` values without changing the ID, and registered a `PUT` method in the router with proper error handling (`404` and `400`).