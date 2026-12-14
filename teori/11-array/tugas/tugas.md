TUGAS RUMAH: TIPE BENTUKAN DAN ARRAY
Algoritma Pemrograman (CDK1GAB4) - Pekan 11: Tipe Bentukan dan Array

================================================================================
#1. SOAL TITIK TENGAH
================================================================================

program TitikTengah
kamus
    type titik : <
        x, y : real
    >
    titik1, titik2, hasilTengah : titik

function tengah(P1, P2 : titik) -> titik
{diterima nilai sumbu dari titik P1 dan P2, untuk mengembalikan
 titik tengah dari P1 dan P2}
kamus
    mid : titik
algoritma
    mid.x <- (P1.x + P2.x) / 2
    mid.y <- (P1.y + P2.y) / 2
    return mid
endfunction

algoritma
    input(titik1.x, titik1.y, titik2.x, titik2.y)
    hasilTengah <- tengah(titik1, titik2)
    output(hasilTengah.x, " ", hasilTengah.y)
endprogram


================================================================================
#2. SOAL LINGKARAN
================================================================================

program Lingkaran
kamus
    type geoCircle : <
        area, circumference : real
    >
    type circle : <
        radius : real,
        color : string,
        property : geoCircle
    >
    lingkaran : circle

procedure isiData(in/out lingkaran : circle)
{I.S. data lingkaran telah siap pada piranti masukan (radius dan color)
 F.S. radius dan color dari lingkaran telah terisi dari masukan}
algoritma
    input(lingkaran.radius, lingkaran.color)
endprocedure

procedure hitung(in/out lingkaran : circle)
{I.S. terdefinisi data lingkaran (radius dan color)
 F.S. area dan circumference dari lingkaran berisi luas dan
 keliling dari lingkaran}
kamus
    constant pi : real = 3.14
algoritma
    lingkaran.property.area <- pi * lingkaran.radius * lingkaran.radius
    lingkaran.property.circumference <- 2 * pi * lingkaran.radius
endprocedure

algoritma
    isiData(lingkaran)
    hitung(lingkaran)
    output(lingkaran.property.area, " ", lingkaran.property.circumference)
endprogram


================================================================================
#3. SOAL LARIK ZIGZAG
================================================================================

program LarikZigzag
kamus
    constant NMAX : integer = 128
    type tabInt : array [1..NMAX] of integer
    A : tabInt
    n : integer
    statusZigzag : boolean

procedure isiArray(in/out T : tabInt, in/out n : integer)
{I.S. terdefinisi bilangan bulat n (0 <= n <= 128) dan n data bilangan bulat pada masukan
 F.S. array T terisi sebanyak n elemen}
kamus
    i : integer
algoritma
    input(n)
    if n > NMAX then
        n <- NMAX
    endif
    i <- 1
    while i <= n do
        input(T[i])
        i <- i + 1
    endwhile
endprocedure

procedure reverseArray(in/out T : tabInt, in n : integer)
{I.S. terdefinisi array T berisi n elemen
 F.S. urutan elemen pada array T terbalik dari belakang ke depan}
kamus
    i, j, temp : integer
algoritma
    i <- 1
    j <- n
    while i < j do
        temp <- T[i]
        T[i] <- T[j]
        T[j] <- temp
        i <- i + 1
        j <- j - 1
    endwhile
endprocedure

function isZigzag(T : tabInt, n : integer) -> boolean
{diberikan array T yang berisi n elemen, mengembalikan true jika pola elemen
 berselang-seling naik-turun atau turun-naik (tidak ada dua elemen bersebelahan sama),
 dan false jika tidak memenuhi}
kamus
    i : integer
    valid : boolean
algoritma
    if n <= 1 then
        return true
    endif

    if n = 2 then
        return (T[1] <> T[2])
    endif

    valid <- true
    i <- 2
    while i < n and valid do
        if not ((T[i] > T[i-1] and T[i] > T[i+1]) or (T[i] < T[i-1] and T[i] < T[i+1])) then
            valid <- false
        endif
        i <- i + 1
    endwhile

    return valid
endfunction

algoritma
    isiArray(A, n)
    statusZigzag <- isZigzag(A, n)
    if statusZigzag then
        output("Zigzag")
    else
        output("Bukan Zigzag")
    endif

    reverseArray(A, n)
    statusZigzag <- isZigzag(A, n)
    if statusZigzag then
        output("Setelah reverse: Zigzag")
    else
        output("Setelah reverse: Bukan Zigzag")
    endif
endprogram


================================================================================
#4. SOAL NILAI UJIAN
================================================================================

program NilaiUjian
{program untuk menyimpan data nilai 2 kelas, dan menampilkan nilai
 tertinggi setiap kelasnya}
kamus
    constant MAX_NILAI : integer = 100
    type tabNilai : array [1..MAX_NILAI] of integer
    nilaiA, nilaiB : tabNilai
    nA, nB, maksA, maksB : integer

procedure inputData(in/out t : tabNilai, in/out n : integer)
{I.S. data nilai suatu kelas telah siap pada piranti masukan
 F.S. t berisi n data nilai suatu kelas}
kamus
    x : integer
algoritma
    n <- 0
    input(x)
    while x >= 0 and n < MAX_NILAI do
        n <- n + 1
        t[n] <- x
        input(x)
    endwhile
endprocedure

function tertinggi(t : tabNilai, n : integer) -> integer
{diberikan array t yang berisi n data nilai, untuk mengembalikan
 nilai tertinggi}
kamus
    i, maks : integer
algoritma
    if n = 0 then
        return 0
    endif
    maks <- t[1]
    i <- 2
    while i <= n do
        if t[i] > maks then
            maks <- t[i]
        endif
        i <- i + 1
    endwhile
    return maks
endfunction

algoritma
    inputData(nilaiA, nA)
    inputData(nilaiB, nB)
    maksA <- tertinggi(nilaiA, nA)
    maksB <- tertinggi(nilaiB, nB)
    output(maksA)
    output(maksB)
endprogram


================================================================================
#5. SOAL BUKU
================================================================================

program TokoBuku
kamus
    constant MAX_BUKU : integer = 500
    type buku : <
        kodeBuku : string,
        judulBuku : string,
        namaPenerbit : string,
        tahunTerbit : integer
    >
    type tabBuku : array [1..MAX_BUKU] of buku

    T : tabBuku
    N, i : integer
    dataBaru : buku
    penerbitCari : string

procedure tambahBuku(in/out T : tabBuku, in/out N : integer, in b : buku)
{I.S. terdefinisi array T yang berisi data sejumlah N buku dan data buku baru b
 F.S. apabila N < MAX_BUKU, array T bertambah 1 buku baru (N bertambah 1);
      apabila array telah penuh (N = MAX_BUKU), tampilkan "data penuh"}
algoritma
    if N < MAX_BUKU then
        N <- N + 1
        T[N] <- b
    else
        output("data penuh")
    endif
endprocedure

procedure cetak(in T : tabBuku, in N : integer, in X : string)
{I.S. terdefinisi array T yang berisi data sejumlah N buku, dan string X
 F.S. menampilkan data buku yang diterbitkan oleh penerbit X}
kamus
    idx : integer
algoritma
    idx <- 1
    while idx <= N do
        if T[idx].namaPenerbit = X then
            output("Kode: ", T[idx].kodeBuku, ", Judul: ", T[idx].judulBuku, ", Penerbit: ", T[idx].namaPenerbit, ", Tahun: ", T[idx].tahunTerbit)
        endif
        idx <- idx + 1
    endwhile
endprocedure

algoritma
    N <- 0
    i <- 1
    while i <= 10 do
        input(dataBaru.kodeBuku, dataBaru.judulBuku, dataBaru.namaPenerbit, dataBaru.tahunTerbit)
        tambahBuku(T, N, dataBaru)
        i <- i + 1
    endwhile

    input(penerbitCari)
    cetak(T, N, penerbitCari)
endprogram