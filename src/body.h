#pragma once
#include <stddef.h>
#include <string.h>
// Arduino-ESP32 2.0.17 String::concat copies length + 1 bytes.
template<class Body,class Read>
bool appendBlock(Body& body,size_t remaining,Read read){
 char buf[513];
 size_t cap=remaining<512?remaining:512;
 int n=read(buf,cap);
 if(n<=0||size_t(n)>cap||memchr(buf,0,n))return false;
 buf[n]=0;
 return body.concat(buf,n);
}
