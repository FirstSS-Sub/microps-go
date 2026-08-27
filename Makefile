TAPDEV = tap0
TAPADDR = 192.0.2.1/24

GO ?= go

.PHONY: all clean tap

all:
	$(GO) build -o test/test.exe ./test

clean:
	rm -f test/test.exe

tap:
	@ip addr show $(TAPDEV) 2>/dev/null || (echo "Create '$(TAPDEV)'"; \
		sudo ip tuntap add mode tap user $$USER name $(TAPDEV); \
		sudo sysctl -w net.ipv6.conf.$(TAPDEV).disable_ipv6=1; \
		sudo ip addr add $(TAPADDR) dev $(TAPDEV); \
		sudo ip link set $(TAPDEV) up; \
		ip addr show $(TAPDEV); \
	)
