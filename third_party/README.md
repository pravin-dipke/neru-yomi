# third_party

`yomi/` is a copy of the yomi revision `go.mod` pins, with `yomi.patch`
applied, and `go.mod` points at it with a `replace`. It is ignored by git.
Recreate it with:

    rev=v0.0.0-20261129123250-580eb0274bbc
    cp -R "$(go env GOMODCACHE)/github.com/y3owk1n/yomi@$rev" yomi
    chmod -R u+w yomi
    cd yomi && git apply ../yomi.patch
