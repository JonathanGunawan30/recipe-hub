package helper

import "database/sql"

func CommitOrRollback(tx *sql.Tx, err *error) {
	if p := recover(); p != nil {
		tx.Rollback()
		panic(p)
	}

	if *err != nil {
		tx.Rollback()
		return
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		*err = commitErr
	}
}
