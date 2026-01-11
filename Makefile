BINARY := krk
INSTALL_PATH := ~/.local/bin

.PHONY: build
build:
	go build -o $(BINARY) .

.PHONY: install
install: build
	mkdir -p $(INSTALL_PATH)
	cp $(BINARY) $(INSTALL_PATH)/$(BINARY)
	@echo "Installed to $(INSTALL_PATH)/$(BINARY)"

.PHONY: uninstall
uninstall:
	rm -f $(INSTALL_PATH)/$(BINARY)
	@echo "Uninstalled $(BINARY)"

.PHONY: clean
clean:
	rm -f $(BINARY)

.PHONY: test
test:
	go test ./...

.PHONY: release
release:
ifndef VERSION
	$(error VERSION is required. Usage: make release VERSION=v1.0.0)
endif
	git tag $(VERSION)
	git push origin $(VERSION)
