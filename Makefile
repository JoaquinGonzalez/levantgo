AS = as
LD = ld
ASFLAGS = --32
LDFLAGS = -melf_i386
LIBSRC = tests/lib/itoa.lev tests/lib/printf.lev
RTLIB = internal/runtime/rt.s

test: $(LIBSRC) $(RTLIB) tests/test.lev
	go run ./cmd/levant tests/lib/itoa.lev > itoa.s
	go run ./cmd/levant tests/test.lev > test.s
	$(AS) $(ASFLAGS) -o itoa.o itoa.s
	$(AS) $(ASFLAGS) -o test.o test.s
	$(AS) $(ASFLAGS) -o rt.o $(RTLIB)
	$(LD) $(LDFLAGS) -o $@ rt.o itoa.o test.o

fib: $(LIBSRC) $(RTLIB) tests/fib.lev
	go run ./cmd/levant tests/lib/itoa.lev > itoa.s
	go run ./cmd/levant tests/fib.lev > fib.s
	$(AS) $(ASFLAGS) -o itoa.o itoa.s
	$(AS) $(ASFLAGS) -o fib.o fib.s
	$(AS) $(ASFLAGS) -o rt.o $(RTLIB)
	$(LD) $(LDFLAGS) -o $@ rt.o itoa.o fib.o

clean:
	rm -f *.s *.o test fib
