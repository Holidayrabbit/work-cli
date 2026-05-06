BINARY_NAME := mp-work
INSTALL_DIR := /usr/local/bin

build:
	CGO_ENABLED=1 go build -o $(BINARY_NAME) .

install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_DIR)..."
	@sudo cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Done."
	@if [ ! -f "$$HOME/.work-cli/config.yaml" ]; then \
		echo ""; \
		echo "First install detected — running initial setup..."; \
		echo ""; \
		$(INSTALL_DIR)/$(BINARY_NAME) config init; \
	fi

uninstall:
	@sudo rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Uninstalled $(BINARY_NAME)"
	@echo "Removing config and data..."
	@rm -rf $(HOME)/.work-cli

update: install

tidy:
	go mod tidy

clean:
	rm -f $(BINARY_NAME)

.PHONY: build install uninstall update tidy clean
