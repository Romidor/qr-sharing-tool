# build notes

## binary's size optimization
-ldflags "-s -w" makes output binary size lesser by excluding symbol table and debug information (-s) and excluding DWARF symbol table (-w).