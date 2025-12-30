module github.com/ghis9917/gator

go 1.25.5

require github.com/ghis9917/config v1.0.0

require github.com/ghis9917/database v1.0.0

require (
	github.com/google/uuid v1.6.0
	github.com/lib/pq v1.10.9
)

replace github.com/ghis9917/config => ./internal/config

replace github.com/ghis9917/database => ./internal/database
