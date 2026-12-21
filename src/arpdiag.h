#pragma once
#include <lwip/etharp.h>
#include <lwip/tcpip.h>
#include <atomic>
// Never acquire the application mutex on the lwIP thread.
std::atomic<uint32_t> arpState{0},arpChanged{0},arpTx{0},arpErrors{0};
std::atomic<bool> arpBusy{false};
struct ArpJob{uint32_t local,gw;bool refresh;} arpJob;
void arpTask(void*){
 static uint8_t prior[6]={};
 static uint32_t lastGw=0;
 uint32_t state=0;
 for(netif *n=netif_list;n;n=n->next){
  if(!netif_is_up(n)||ip4_addr_get_u32(netif_ip4_addr(n))!=arpJob.local||ip4_addr_get_u32(netif_ip4_gw(n))!=arpJob.gw)continue;
  const ip4_addr_t *gateway=netif_ip4_gw(n),*found=nullptr;
  eth_addr *mac=nullptr;state=1;
  if(etharp_find_addr(n,gateway,&mac,&found)>=0&&mac){
   state=2;
   if(lastGw==arpJob.gw&&memcmp(prior,mac->addr,6))arpChanged++;
   memcpy(prior,mac->addr,6);lastGw=arpJob.gw;
  }
  if(arpJob.refresh){
   if(etharp_request(n,gateway)==ERR_OK)arpTx++;else arpErrors++;
  }
  break;
 }
 arpState=state;arpBusy=false;
}
void inspectARP(uint32_t addr,uint32_t gw,bool refresh){
 static uint32_t last=0;
 if(!addr||!gw||(!refresh&&millis()-last<5000)||arpBusy.exchange(true))return;
 last=millis();arpJob={addr,gw,refresh};
 if(tcpip_try_callback(arpTask,nullptr)!=ERR_OK){arpErrors++;arpBusy=false;}
}
