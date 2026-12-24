// Copyright 2005 Example
#include <string.h>

#include "game.h"

// TODO: split this function
int QDECL G_Think(int a, int b) {

  char name[4];
  strcpy(name, "ok"); // this comment makes the line longer than the limit
  if (a > 0) {
    while (b > 0 && a > b) {
      if (b == 3) {
        b--;   
      }
      b--;
    }
  } else if (b) {
    a = b; /* values are seperated */
  }
  return a;
}
