// Copy a complete render while holding the display lock. Never hold it for socket IO.
// Wire prefix: layout[21], page, mode, generation[8 hex], then RGB565 runs.
esp_err_t snapshot(httpd_req_t *r,uint32_t last,bool ws){
 uint32_t started=millis();
 std::unique_ptr<uint8_t[]> out;
 size_t size=32;
 {
  Lock lock;
  static uint32_t cached=0,hash=0;
  static size_t packed=0;
  if(cached!=serialFrame||!hash){
   packed=32;hash=2166136261u;
   encodeRuns(fb,32400,[&](uint8_t n,uint16_t v){
    hash=(hash^((uint32_t(n)<<16)|v))*16777619u;
    packed+=3;return true;
   });
   if(!hash)hash=1;
   cached=serialFrame;
  }
  size_t need=last==hash?32:packed;
  if(need<=49152)out.reset(new(std::nothrow) uint8_t[need]);
  if(!out){
   frameErrors++;return ESP_FAIL;
  }
  memcpy(out.get(),cfg.c_str(),21);
  out[21]='0'+page;out[22]='0'+charts;
  char id[9];snprintf(id,sizeof id,"%08x",hash);
  memcpy(out.get()+23,id,8);out[31]='R';
  if(need>32)encodeRuns(fb,32400,[&](uint8_t n,uint16_t v){
   out[size++]=n;out[size++]=v&255;out[size++]=v>>8;return true;
  });
 }
 esp_err_t result;
 if(ws){
  httpd_ws_frame_t packet={};
  packet.type=HTTPD_WS_TYPE_BINARY;packet.payload=out.get();packet.len=size;
  result=httpd_ws_send_frame(r,&packet);
 }else{
  httpd_resp_set_type(r,"application/octet-stream");
  httpd_resp_set_hdr(r,"Cache-Control","no-store");
  result=httpd_resp_send(r,(const char*)out.get(),size);
 }
 {Lock lock;if(result==ESP_OK)frames++;else frameErrors++;
  if(ws)wsMax=max(uint32_t(wsMax),uint32_t(millis()-started));}
 return result;
}
esp_err_t liveRoute(httpd_req_t *r){
 if(r->method==HTTP_GET)return ESP_OK;
 httpd_sess_set_send_override(r->handle,httpd_req_to_sockfd(r),sendAll);
 uint8_t msg[42]={};
 httpd_ws_frame_t packet={};packet.payload=msg;
 if(httpd_ws_recv_frame(r,&packet,41)!=ESP_OK||packet.type!=HTTPD_WS_TYPE_TEXT||
    packet.len!=40||memcmp(msg,sessionKey.c_str(),32))return ESP_FAIL;
 return snapshot(r,strtoul((char*)msg+32,nullptr,16),true);
}
