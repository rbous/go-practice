#include <stdio.h>
#include <stdint.h>
#include <string.h>

typedef struct {
    uint32_t magic;
    char     version[16];
    uint64_t payload_size;
} __attribute__((packed)) manifest_t;

int main() {
    // write
    manifest_t m;
    m.magic = 0xDEADBEEF;
    strncpy(m.version, "2.1.0", sizeof(m.version));
    m.payload_size = 1024 * 1024 * 500; // 500MB

    FILE *f = fopen("/tmp/manifest.bin", "wb");
    fwrite(&m, sizeof(manifest_t), 1, f);
    fclose(f);

    // read back
    manifest_t m2;
    FILE *f2 = fopen("/tmp/manifest.bin", "rb");
    fread(&m2, sizeof(manifest_t), 1, f2);
    fclose(f2);

    printf("magic: 0x%X\n", m2.magic);
    printf("version: %s\n", m2.version);
    printf("payload_size: %lu bytes\n", m2.payload_size);

    return 0;
}