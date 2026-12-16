APP_NAME=otter-survival
CMD=.
BUILD_DIR=build

.PHONY: clean run

clean:
	rm -rf $(BUILD_DIR)

run:
	go run $(CMD)

build:
	go build -o $(BUILD_DIR)/$(APP_NAME).exe $(CMD)
