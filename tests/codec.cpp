#include "../src/codec.h"
#include <cassert>
#include <vector>
int main(){
 for(unsigned width:{1,2,254,255,256,32400}){
  std::vector<uint16_t> image(32400),decoded;
  for(unsigned i=0;i<image.size();i++) image[i]=uint16_t(i/width);
  bool ok=encodeRuns(image.data(),image.size(),[&](uint8_t n,uint16_t v){
   assert(n);decoded.insert(decoded.end(),n,v);return true;
  });
  assert(ok && decoded==image);
  assert(!encodeRuns(image.data(),image.size(),[](uint8_t,uint16_t){return false;}));
 }
}
