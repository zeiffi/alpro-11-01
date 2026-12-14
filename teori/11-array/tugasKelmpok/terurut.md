program TerurutMembesar
kamus
    x, y : integer

procedure mengurutkan(in/out a, b : integer)
{I.S. terdefinisi bilangan bulat a dan b
 F.S. nilai a < b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan}
kamus
    temp : integer
algoritma
    if a > b then
        temp <- a
        a <- b
        b <- temp
    endif
endprocedure

algoritma
    input(x, y)
    while x <> y do
        mengurutkan(x, y)
        output(x, " ", y)
        input(x, y)
    endwhile
endprogram