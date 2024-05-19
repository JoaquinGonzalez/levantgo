test: internal/runtime/rt.o tests/test.o
	ld -melf_i386 internal/runtime/rt.o tests/test.o -o test

tests/test.s: cmd/miroh tests/test.miroh
	go run ./cmd/miroh tests/test.miroh > tests/test.s

tests/test.o: tests/test.s
	as --32 tests/test.s -o tests/test.o

internal/runtime/rt.o: internal/runtime/rt.s
	as --32 -o internal/runtime/rt.o internal/runtime/rt.s

clean:
	rm -f tests/*.s tests/*.o internal/runtime/*.o test
