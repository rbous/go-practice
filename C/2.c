#include <stdio.h>

int main() {
    int arr[5] = {10, 20, 30, 40, 50};
    int *p = arr;

    printf("*p = %d\n", *p);
    p++;
    printf("*p after p++ = %d\n", *p);
    printf("*(p+2) = %d\n", *(p + 2));

    return 0;
}