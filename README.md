# Miroh

Miroh is an experimental programming language made in Go

## Example program

```
a = 6;
if (a > 5) {
        a = 1;
        a = pow(2, a);
        print(a);
}
if (a == 2) {
        a = a + 1;
        print(pow(2, a * 2));
        if (a > 2) {
                print(sqrt(a));
                a = 99;
                if ((a * 10) > 900) {
                        print(900);
                }
        }
        if (a < 2) {
                print(a * 10);
        }
        if (a > 98) {
                print(pow(2, a - 90));
        }
}

```

## TODO

* ~~Implement while loops~~
* Implement arrays
* Implement strings
* Improve error handling
* Improve lexical and parsing error logging
