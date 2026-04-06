#include <stdio.h>

typedef struct {
    char    a;
    int     b;
    char    c;
} __attribute__((packed)) packed_t;

int main() {
    printf("size of packed struct: %zu\n", sizeof(packed_t));
    return 0;
}