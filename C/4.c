#include <stdio.h>
#include <stdlib.h>

int main() {
    int *p = malloc(sizeof(int));
    *p = 42;
    free(p);

    printf("value after free: %d\n", *p);

    return 0;
}