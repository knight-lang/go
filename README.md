# Knight v4.0.0a: Go Edition
This is a [Knight 4.0.0a](https://github.com/knight-lang/knight-lang) implementation in Go. More details about Knight, its license, and specifications can be found in the [knight-lang](https://github.com/knight-lang/knight-lang) repo.

# Compiling
Simply run `go build ./cmd/knight` to build it. You can then execute it via `./knight (-e 'expr' | -f filename) ...`.

# Exemplar
This implementation is an "exemplar" implementation, so that people can get an idea of how Knight implementations might look. It has no fancy tricks or optimizations, and is thoroughly documented. If you don't know how to get started writing a Knight program, take a look at this one!

It does, however, provide some extensions that aren't required by the knight spec, as a convenience for people using it to execute Knight programs:

- Integers are 64 bit, instead of the required 32.
- UTF-8 is fully supported throughout, instead of just the required ASCII-subset that Knight requires
- Some forms of undefined behaviour are handled by returning `error`s (such as syntax errors, or type errors like `+ TRUE 1`). Not _all_ forms are handled, and things like integer wraparound are just ignored.
- Parenthesis checking is performed: If `( ... )` is present in a program, this implementation ensures they surround exactly a single expression.
- The `EVAL`, `` ` ``, and `USE` extension functions are all supported, and the `USE` extension loads from `KNIGHTLIB` by default.
- `CALL`'s argument can be followed by `{ ... }` (eg `CALL add { 3 4 }`), and these values will be assigned to the variables `_1`, `_2`, ... (as well as the value `_args` to all arguments) before calling the block. Upon returning from the block, the old values of these variables are restored. This provides a convenient way to pass "parameters" to blocks
- `_argv` is populated by additional arguments after the `-e` or `-f` on the command line
