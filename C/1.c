#include <stdio.h>

int main() {
    int x = 5;
    int *p = &x;

    printf("x = %d\n", x);
    printf("p = %p\n", p);
    printf("*p = %d\n", *p);

    *p = 99;
    printf("x after *p = 99: %d\n", x);

    return 0;
}