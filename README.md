## this is a test from T.

This was a screening test, the description is in the main.go file.

## Run this

Need go 1.22 or above.

* clone the repo

```shell
 go mod tidy
```

```shell
go run main.go
```

this will run directly in port **9000**


### cURLs

### create an event
```shell
curl --location 'localhost:9000/events' \
--header 'Content-Type: application/json' \
--data '{
"title": "test",
"description": "evt description",
"start_time": 1262304000,
"end_time": 1262404000
}'
```

### get all events
```shell
curl --location 'localhost:9000/events'
```

### get event by ID
```shell
curl --location 'localhost:9000/events/{id}'
```