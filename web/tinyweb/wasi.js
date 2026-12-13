// What TinyGo built for WASI asks of the system that Emscripten does not
// give (package-tinyweb.sh). The page has no folders, arguments,
// sockets or waiting to hand over: each says so.
addToLibrary({
  fd_prestat_get: (fd, p) => 8, // EBADF: no folders
  fd_prestat_dir_name: (fd, p, n) => 8,
  args_sizes_get: (argc, size) => { // no arguments
    HEAPU32[argc >> 2] = 0;
    HEAPU32[size >> 2] = 0;
    return 0;
  },
  args_get: (argv, buf) => 0,
  poll_oneoff: (inp, out, n, done) => 52, // ENOSYS
  sock_recv: () => 52,
  sock_send: () => 52,
});
