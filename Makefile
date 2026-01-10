BINARY := korok
INSTALL_PATH := ~/.local/bin

.PHONY: build install uninstall clean test

build:
	go build -o $(BINARY) .

install: build
	mkdir -p $(INSTALL_PATH)
	cp $(BINARY) $(INSTALL_PATH)/$(BINARY)
	@echo "Installed to $(INSTALL_PATH)/$(BINARY)"

uninstall:
	rm -f $(INSTALL_PATH)/$(BINARY)
	@echo "Uninstalled $(BINARY)"

clean:
	rm -f $(BINARY)

test:
	go test ./...
