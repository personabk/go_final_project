package db

func Tasks(limit int) ([]*Task, error) {
	tasks := make([]*Task, 0) // не nil — чтобы в JSON было "tasks": [], а не null

	query := `SELECT id, date, title, comment, "repeat" FROM scheduler ORDER BY date ASC, id ASC LIMIT ?`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		task := &Task{}

		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
