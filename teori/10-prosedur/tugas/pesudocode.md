# 1.Soal Paket Donat

prosedur

procedure kemasDonat(in total: integer, in/out p12, p6, p1: integer)
{I.S. terdefinisi bilangan bulat yang menyatakan total donat
 F.S. variabel p12, p6 dan p1 berisi banyak paket isi 12, 6 dan 1 dari total donat}
kamus
    sisa: integer
algoritma
    p12 <- total div 12
    sisa <- total mod 12
    p6 <- sisa div 6
    p1 <- sisa mod 6
endprocedure

Program Utama

program PaketDonat
kamus
    totalDonat, paket12, paket6, satuan: integer
algoritma
    input(totalDonat)
    kemasDonat(totalDonat, paket12, paket6, satuan)
    output(paket12, "paket isi 12")
    output(paket6, "paket isi 6")
    output(satuan, "satuan")
endprogram

# 2.Soal Konversi Berat

-Prosedur

procedure konversiBerat(in kg: real, in/out gram, ons, pon: real)
{I.S. terdefinisi berat dalam satuan kilogram (kg)
 F.S. variabel gram, ons, dan pon berisi hasil konversi dari kg}
algoritma
    gram <- kg * 1000
    ons <- gram / 100
    pon <- gram / 500
endprocedure

-Program Utama

program KonversiBeratProgram
kamus
    beratKg, hasilGram, hasilOns, hasilPon: real
algoritma
    input(beratKg)
    konversiBerat(beratKg, hasilGram, hasilOns, hasilPon)
    output(hasilGram, "g", hasilOns, "ons", hasilPon, "pon")
endprogram

# 3.Soal Terurut Menurun

Prosedur:

procedure mengurutkanMenurun(in/out a, b: integer)
{I.S. terdefinisi bilangan bulat a dan b
 F.S. nilai a >= b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan}
kamus
    temp: integer
algoritma
    if a < b then
        temp <- a
        a <- b
        b <- temp
    endif
endprocedure

Program Utama:

program TerurutMenurun
kamus
    x, y: integer
algoritma
    input(x, y)
    while x <> y do
        mengurutkanMenurun(x, y)
        output(x, y)
        input(x, y)
    endwhile
endprogram

# 4.Soal Tracing 


Program awal:
m <- 5
procX(m, m)
output(m) // baris ke-13

a- Parameter: in p, q: integer
   - Nilai awal m = 5.
   - p dan q bertipe 'in' (menerima salinan nilai saja), sehingga perubahan p dan q tidak memengaruhi m.
   - Di dalam procX: p menjadi 5 * 2 = 10, lalu q menjadi 10 + 5 = 15 (hanya lokal).
   - Output baris ke-13: 5

b- Parameter: in p: integer, in/out q: integer
   - Nilai awal m = 5.
   - p bertipe 'in' (salinan lokal), sedangkan q bertipe 'in/out' (terhubung langsung ke m).
   - Di dalam procX: p menjadi 5 * 2 = 10, lalu q (yaitu m) menjadi 10 + 5 = 15.
   - Output baris ke-13: 15

c- Parameter: in/out p: integer, in q: integer
   - Nilai awal m = 5.
   - p bertipe 'in/out' (terhubung langsung ke m), sedangkan q bertipe 'in' (salinan lokal).
   - Di dalam procX: p (yaitu m) menjadi 5 * 2 = 10, lalu q menjadi 10 + 5 = 15 (hanya lokal).
   - Output baris ke-13: 10

d- Parameter: in/out p, q: integer
   - Nilai awal m = 5.
   - p dan q sama-sama bertipe 'in/out' dan menerima variabel m yang sama (aliasing), sehingga keduanya mengacu ke nilai/alamat yang sama.
   - Di dalam procX: p (dan m/q) menjadi 5 * 2 = 10, lalu q (dan m) menjadi 10 + 10 = 20.
   - Output baris ke-13: 20