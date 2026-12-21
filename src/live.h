// Copy a complete render while holding the display lock. Never hold it for socket IO.
// Wire prefix: layout[21], page, mode, generation[8 hex], then RGB565 runs.
esp_err_t snapshot(httpd_req_t *r,uint32_t last,Command *cmd){
 uint32_t started=millis();
 std::unique_ptr<uint8_t[]> out;
 size_t size=32;
 {
  PictureLock frameGuard;
  static uint32_t cached=0,hash=0;
  static size_t packed=0;
  static uint8_t runs[8192];
  if(cached!=serialFrame||!hash){
   packed=32;hash=2166136261u;
   encodeRuns(fb,32400,[&](uint8_t n,uint16_t v){
    hash=(hash^((uint32_t(n)<<16)|v))*16777619u;
    if(packed+3<=sizeof runs){runs[packed]=n;runs[packed+1]=v&255;runs[packed+2]=v>>8;}
    packed+=3;return true;
   });
   if(!hash)hash=1;
   cached=serialFrame;
  }
  size_t need=last==hash?32:packed;
  if(need<=49152)out.reset(new(std::nothrow) uint8_t[need]);
  if(!out){
   Lock lock;frameErrors++;return ESP_FAIL;
  }
  memcpy(out.get(),pictureHeader,23);
  char id[9];snprintf(id,sizeof id,"%08x",hash);
  memcpy(out.get()+23,id,8);out[31]='R';
  if(need>32&&need<=sizeof runs){memcpy(out.get()+32,runs+32,need-32);size=need;}
  else if(need>32)encodeRuns(fb,32400,[&](uint8_t n,uint16_t v){
   out[size++]=n;out[size++]=v&255;out[size++]=v>>8;return true;
  });
 }
 esp_err_t result;
 if(cmd){
  return cmd->answer(200,out.get(),size);
 }else{
  httpd_resp_set_type(r,"application/octet-stream");
  httpd_resp_set_hdr(r,"Cache-Control","no-store");
  result=httpd_resp_send(r,(const char*)out.get(),size);
 }
 {Lock lock;if(result==ESP_OK)frames++;else frameErrors++;
  }
 return result;
}
