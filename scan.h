#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>

#include <tree_sitter/api.h>

typedef struct {
	uint16_t sym;
	uint8_t named;
	uint8_t extra;
	uint32_t start;
	uint32_t end;
	uint32_t next;
} treescan_rec;

typedef struct {
	TSParser *parser;
	TSTreeCursor cursor;
	bool walked;
	treescan_rec *recs;
	uint32_t count;
	uint32_t cap;
} treescan_scan_t;

treescan_scan_t *treescan_new(const TSLanguage *language);
void treescan_free(treescan_scan_t *s);
int treescan_scan(treescan_scan_t *s, const char *src, uint32_t len, const uint8_t *roots, const uint8_t *descend);
