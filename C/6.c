

#include <stdio.h>
#include <string.h>

int main() {
    char noise[64] = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
    char buf[5];
    buf[0] = 'h';
    buf[1] = 'i';
    printf("%s\n", buf);
    return 0;
}