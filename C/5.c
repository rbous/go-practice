#include <stdio.h>
#include <string.h>

int main() {
    char buf[8];
    strcpy(buf, "hello, this is way too long for the buffer");

    printf("%s\n", buf);

    return 0;
}