#include <cstdio>
#include <cstring>
#include <windows.h>

typedef unsigned int(__stdcall *f_cb)(const char *, int, unsigned int, const char *);
typedef int(__cdecl *f_unarc)(f_cb, const char *, const char *, const char *,
                              const char *, const char *, const char *,
                              const char *, const char *, const char *,
                              const char *);

// The log handle: a private, non-inheritable copy of stdout taken at startup.
// Once unarc.dll starts an external compressor on <stdin>/<stdout> pipes, the
// original stdout handle can end up in that compressor's output stream.
static HANDLE log_out = INVALID_HANDLE_VALUE;
static CRITICAL_SECTION log_lock;

static void log_line(const char *s) {
  DWORD n;
  EnterCriticalSection(&log_lock);
  WriteFile(log_out, s, (DWORD)strlen(s), &n, NULL);
  LeaveCriticalSection(&log_lock);
}

unsigned int __stdcall cb(const char *a, int b, unsigned int c, const char *d) {
  // c carries byte offsets/totals that exceed INT_MAX for larger archives;
  // print it unsigned so progress parsing doesn't see negative numbers.
  char buf[2048];
  snprintf(buf, sizeof buf, "%s %d %u %s\n", a, b, c, d);
  log_line(buf);
  return 0;
}

int main(int argc, char **argv) {
  InitializeCriticalSection(&log_lock);
  HANDLE std_out = GetStdHandle(STD_OUTPUT_HANDLE);
  if (!DuplicateHandle(GetCurrentProcess(), std_out, GetCurrentProcess(),
                       &log_out, 0, FALSE, DUPLICATE_SAME_ACCESS))
    log_out = std_out;

  char buf[2048];
  if (argc < 8) {
    snprintf(buf, sizeof buf,
             "usage: %s <unarc.dll> <cmd> <opt1> <opt2> <opt3> <opt4> <archive>\n"
             "example: %s unarc.dll x -o+ -dpout -wtmp -cfgarc.ini fg-01.bin\n",
             argv[0], argv[0]);
    log_line(buf);
    return 1;
  }

  HINSTANCE h = LoadLibraryA(argv[1]);
  if (!h) {
    snprintf(buf, sizeof buf, "ERROR: could not load %s\n", argv[1]);
    log_line(buf);
    return 1;
  }

  f_unarc unarc = (f_unarc)GetProcAddress(h, "FreeArcExtract");
  if (!unarc) {
    snprintf(buf, sizeof buf, "ERROR: FreeArcExtract not found in %s\n", argv[1]);
    log_line(buf);
    return 1;
  }

  const char *n = "";
  int ret = unarc(&cb, argv[2], argv[3], argv[4], argv[5], argv[6], argv[7],
                  argc > 8 ? argv[8] : n, argc > 9 ? argv[9] : n, n, n);

  snprintf(buf, sizeof buf, "Exit code: %d\n", ret);
  log_line(buf);

  // unarc.dll's CLS helpers / DLL detach can deadlock on a clean process exit
  // under Wine (observed: output fully written, process never returns).
  // Skip DLL_PROCESS_DETACH and atexit handling entirely.
  TerminateProcess(GetCurrentProcess(), ret);
  return ret; // unreachable
}
