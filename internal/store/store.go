package store

import bolt "go.etcd.io/bbolt"

var DB *bolt.DB

func Open() error {
	db, err := bolt.Open("gotorrent.db", 0600, nil)
	if err != nil {
		return err
	}
	defer db.Close()

	DB = db
	return nil
}
