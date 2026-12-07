package database

type Wrapper func(Querier) Querier

func (db *DB) Wrap(wrapper Wrapper) {
	db.wrapper = wrapper
}
