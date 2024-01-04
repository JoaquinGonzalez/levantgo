# Miroh

Miroh is an experimental programming language made in Go

## Example program

```
def itoa(n: int): string {
	def str: byte[64]{};
	def _n: int;
	def r: int;
	def stri: int;
	def c: byte;
	def m: int;
	
	stri = 61;
	_n = n;
	while _n > 0 {
		r = mod(_n, 10);
		if r == 0 {
			r = 1;
		}
		str[stri] = r + 48;
		stri = stri - 1;
		_n = _n / 10;
	}
	str[63] = 0;
	str[62] = 10;
	ret str + stri + 1;
}

def fib(n: int): int {
	def current: int;
	def next: int;
	def i: int;
	def new: int;

	current = 0;
	next = 1;
	i = 0;
	while i < n {
		new = next + current;
		current = next;
		next = new;
		i = i + 1;
	}
	ret current;
}

def main(): int {
	print(itoa(fib(10)));
	ret 0;
}
```

```
$ as --32 rt.s -o rt.o
$ miroh fib.miroh > fib.s
$ as --32 fib.s -o fib.o
$ ld -melf_i386 rt.o fib.o -o fib
$ ./fib
55
```

## TODO

* ~~Implement while loops~~
* ~~Implement arrays~~
* ~~Implement functions~~
* ~~Implement strings~~
* ~~Generate X86 assembly~~
* Improve error handling
* Improve lexical and parsing error logging
