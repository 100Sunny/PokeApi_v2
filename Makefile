COMPOSE ?= docker compose

.PHONY: build run stop clean keys run-tests

build: keys
	$(COMPOSE) build

run: build
	$(COMPOSE) up -d

# Stops and removes containers and networks (images are kept; see `clean`)
stop:
	$(COMPOSE) down --remove-orphans

# Also remove the images built by compose
clean:
	$(COMPOSE) down --remove-orphans --rmi local

# Throw-away SSH keys for the users `op` and `dev`
keys: keys/op_key keys/dev_key keys/jump_key.pub

keys/%_key:
	mkdir -p keys
	ssh-keygen -q -t ed25519 -N '' -C '$*@lab4' -f $@

keys/jump_key.pub: keys/op_key.pub keys/dev_key.pub
	cat $^ > $@

# run-tests:
# 	./tests/run_tests.sh
