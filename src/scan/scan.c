#include "src/lib.c"
#include "scan.h"

static int treescan_emit(TSTreeCursor *c, treescan_scan_t *s) {
	if (s->count == s->cap) {
		uint32_t cap = s->cap ? s->cap * 2 : 1024;
		treescan_rec *grown = realloc(s->recs, cap * sizeof(treescan_rec));
		if (!grown) return 0;
		s->recs = grown;
		s->cap = cap;
	}
	TSNode node = ts_tree_cursor_current_node(c);
	uint32_t at = s->count++;
	treescan_rec *r = &s->recs[at];
	r->sym = ts_node_symbol(node);
	r->named = ts_node_is_named(node);
	r->extra = ts_node_is_extra(node);
	r->start = ts_node_start_byte(node);
	r->end = ts_node_end_byte(node);
	if (ts_tree_cursor_goto_first_child(c)) {
		do {
			if (!treescan_emit(c, s)) return 0;
		} while (ts_tree_cursor_goto_next_sibling(c));
		ts_tree_cursor_goto_parent(c);
	}
	s->recs[at].next = s->count;
	return 1;
}

static int treescan_visit(TSTreeCursor *c, treescan_scan_t *s, const uint8_t *roots, const uint8_t *descend) {
	TSSymbol sym = ts_node_symbol(ts_tree_cursor_current_node(c));
	if (roots[sym] && !treescan_emit(c, s)) return 0;
	if (!descend[sym] || !ts_tree_cursor_goto_first_child(c)) return 1;
	do {
		if (!ts_node_is_extra(ts_tree_cursor_current_node(c)) && !treescan_visit(c, s, roots, descend)) return 0;
	} while (ts_tree_cursor_goto_next_sibling(c));
	ts_tree_cursor_goto_parent(c);
	return 1;
}

int treescan_scan(treescan_scan_t *s, const char *src, uint32_t len, const uint8_t *roots, const uint8_t *descend) {
	s->count = 0;
	TSTree *tree = ts_parser_parse_string(s->parser, NULL, src, len);
	if (!tree) return -1;
	TSNode root = ts_tree_root_node(tree);
	int ok = ts_node_has_error(root) ? 0 : 1;
	if (ok) {
		if (s->walked) {
			ts_tree_cursor_reset(&s->cursor, root);
		} else {
			s->cursor = ts_tree_cursor_new(root);
			s->walked = true;
		}
		ok = roots ? treescan_visit(&s->cursor, s, roots, descend) : treescan_emit(&s->cursor, s);
		if (!ok) ok = -1;
	}
	ts_tree_delete(tree);
	return ok;
}

treescan_scan_t *treescan_new(const TSLanguage *language) {
	treescan_scan_t *s = calloc(1, sizeof(treescan_scan_t));
	s->parser = ts_parser_new();
	ts_parser_set_language(s->parser, language);
	return s;
}

void treescan_free(treescan_scan_t *s) {
	if (s->walked) ts_tree_cursor_delete(&s->cursor);
	ts_parser_delete(s->parser);
	free(s->recs);
	free(s);
}
