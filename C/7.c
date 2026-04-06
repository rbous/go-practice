#include <stdio.h>

typedef struct {
    char    a;
    int     b;
    char    c;
    char    d;
} unpacked_t;

int main() {
    printf("size of char: %zu\n", sizeof(char));
    printf("size of int: %zu\n", sizeof(int));
    printf("size of struct: %zu\n", sizeof(unpacked_t));

    return 0;
}