#pragma once
#include <mbedtls/gcm.h>
#include <mbedtls/pkcs5.h>
#include <mbedtls/md.h>
#include <mbedtls/version.h>
#include <atomic>
// One command per connection. Client and server contribute fresh random bytes.
// Header and each <=1024 byte block are authenticated before use.
static uint8_t salt58[16],admin58[32],agent58[32];
static std::atomic<bool> ready58{false};
static std::atomic<unsigned> calls58{0},failed58{0};
static bool hmac58(const uint8_t *key,size_t size,const uint8_t *data,size_t len,uint8_t *out){
 return !mbedtls_md_hmac(mbedtls_md_info_from_type(MBEDTLS_MD_SHA256),key,size,data,len,out);
}
bool keys58(){
 esp_fill_random(salt58,16);
 const uint8_t *password=(const uint8_t*)ADMIN_PASS.c_str();
#if MBEDTLS_VERSION_MAJOR >= 3
 int ret=mbedtls_pkcs5_pbkdf2_hmac_ext(MBEDTLS_MD_SHA256,password,ADMIN_PASS.length(),salt58,16,100000,32,admin58);
#else
 mbedtls_md_context_t ctx;mbedtls_md_init(&ctx);
 int ret=mbedtls_md_setup(&ctx,mbedtls_md_info_from_type(MBEDTLS_MD_SHA256),1);
 if(!ret)ret=mbedtls_pkcs5_pbkdf2_hmac(&ctx,password,ADMIN_PASS.length(),salt58,16,100000,32,admin58);
 mbedtls_md_free(&ctx);
#endif
 return !ret&&hmac58((const uint8_t*)PUSH_KEY.c_str(),PUSH_KEY.length(),(const uint8_t*)"NX58-agent",10,agent58);
}
struct Command {
#ifdef ARDUINO
 httpd_req_t* webRequest=nullptr;
#endif
 int fd;bool agent=false,write=false;
 uint8_t op=0;uint32_t size=0,rx=0,tx=0,started;
 uint16_t interval=0;
 String extra;
 mbedtls_gcm_context g;
 uint8_t block[1040];
 explicit Command(int socket):fd(socket),started(millis()){mbedtls_gcm_init(&g);}
 ~Command(){mbedtls_gcm_free(&g);}
 bool transfer(bool sending,uint8_t*p,size_t n){
  while(n){
   if(millis()-started>(op==12?115000u:5000u))return false;
   int k=sending?::send(fd,p,n,0):recv(fd,p,n,0);
   if(k<=0)return false;
   p+=k;n-=k;
  }
  return true;
 }
 bool read(void*dst,size_t n){
#ifdef ARDUINO
  if(webRequest){
   size_t done=0;
   while(done<n){int got=httpd_req_recv(webRequest,(char*)dst+done,n-done);if(got<=0)return false;done+=got;}
   return true;
  }
#endif
  if(n>1024||!transfer(false,block,n+16))return false;
  uint8_t iv[12]={};memcpy(iv+8,&rx,4);rx++;
  return !mbedtls_gcm_auth_decrypt(&g,n,iv,12,nullptr,0,block+n,16,block,(uint8_t*)dst);
 }
 bool sendRecord(const uint8_t*src,size_t n){
  uint8_t iv[12]={1};memcpy(iv+8,&tx,4);tx++;
  if(n>1024||mbedtls_gcm_crypt_and_tag(&g,MBEDTLS_GCM_ENCRYPT,n,iv,12,nullptr,0,src,block,16,block+n))return false;
  return transfer(true,block,n+16);
 }
 bool begin(){
  uint8_t hello[52],key[32],head[8];
  if(!transfer(false,hello,20)||memcmp(hello,"NX8",3)||hello[3]>1)return false;
  agent=hello[3];memcpy(hello+20,salt58,16);esp_fill_random(hello+36,16);
  if(!transfer(true,hello+20,32)||!hmac58(agent?agent58:admin58,32,hello,52,key))return false;
  int rc=mbedtls_gcm_setkey(&g,MBEDTLS_CIPHER_ID_AES,key,256);
  memset(key,0,sizeof key);
  if(rc||!read(head,8))return false;
  op=head[0];write=head[1];memcpy(&size,head+4,4);
  if(head[1]>1||head[2]||head[3]||write!=(size!=0))return false;
  if(agent)return (op==20&&!write)||(op>=21&&op<=25&&write&&size<=1800);
  if(op==12)return write&&size>=65536&&size<=1310720;
  if(!op||op>14||size>64)return false;
  if(op==2||op==3)return write;
  if(op==1||op==4||op==5||op==6||op==7)return !write;
  return true;
 }
 esp_err_t answer(int code,const void*data,size_t n){
#ifdef ARDUINO
  if(webRequest){
   if(extra.length()==12)httpd_resp_set_hdr(webRequest,"X-Extra",extra.c_str());
   return reply(webRequest,code,(const char*)data);
  }
#endif
  uint8_t head[20]={};uint16_t status=code;uint32_t len=n;
  memcpy(head,&status,2);memcpy(head+2,&interval,2);memcpy(head+4,&len,4);
  if(extra.length()==12)memcpy(head+8,extra.c_str(),12);
  if(!sendRecord(head,20))return ESP_FAIL;
  auto p=(const uint8_t*)data;
  while(n){size_t bytes=n>1024?1024:n;if(!sendRecord(p,bytes))return ESP_FAIL;p+=bytes;n-=bytes;}
  return ESP_OK;
 }
};
esp_err_t reply(Command*r,int status,const char*msg=""){return r->answer(status,msg,strlen(msg));}
bool receive(Command*r,String& body,size_t limit){
 if(!r->size||r->size>limit||!body.reserve(r->size))return false;
 char tmp[1025];
 while(body.length()<r->size){
  size_t n=r->size-body.length();if(n>1024)n=1024;
  if(!r->read(tmp,n)||memchr(tmp,0,n))return false;
  tmp[n]=0;if(!body.concat(tmp,n))return false;
 }
 return true;
}
