# Miroh

Miroh is an experimental programming language made in Go

## Example program

```
def fib(n) {
	current = 0;
	next = 1;
	i = 0;
	while i < n {
		new = next + current;
		current = next;
		next = new;
		i = i + 1;
	}
	print(current);
}

fib(10);
```

## TODO

* ~~Implement while loops~~
* ~~Implement arrays~~
* ~~Implement functions~~
* ~~Implement strings~~
* Improve error handling
* Improve lexical and parsing error logging
