// Layout indexes 0..15 remain compatible with the 4.2 editor.
// 16/17 size per host, 18 chart window, 19 brightness, 20 auto fallback.
bool validLayout(const String& v){
 if(v.length()!=21)return false;
 for(int i=0;i<21;i++){
 int limit=i==19?9:i==20?1:i>=16?2:i==11?6:(i==4||i==9||i==10)?3:10;
 int value=v[i]-48;
 if(value<0||value>limit||((i<4||i==12||i==13)&&(value==8||value==9)))return false;
 }
 for(int h=0;h<2;h++){
 bool any=false;for(int j=0;j<4;j++)any|=v[h*5+j]!=':';
 if(!any||(v[12+h*2]==':'&&v[13+h*2]==':'))return false;
 }
 return true;
}
void brightness(){ledcWrite(5,(cfg[19]-47)*255/10);}
String guestList;
int sizeOfText(const String& s,int height){
 int w=0;for(unsigned i=0;i<s.length();i++)w+=(glyphs[s[i]-32][0]*height+8)/16;return w;
}
void textAt(int x,int y,const String& s,uint16_t color,int height,bool right,int limit){
 while(height>8&&sizeOfText(s,height)>limit)height--;
 if(right)x-=sizeOfText(s,height);
 for(unsigned k=0;k<s.length();k++){
 auto g=glyphs[s[k]-32];int w=(g[0]*height+8)/16;
 for(int j=0;j<height;j++)for(int i=0;i<w;i++){
 int a=i*16/height,b=j*16/height;
 if(a<24&&(g[1+b*3+a/8]&(128>>(a%8))))box(x+i,y+j,1,1,color);
 }
 x+=w;
 }
}
int sourceFor(int h,int m){return h&&m>=3&&m<=7?2:h;}
int metric(int id,int m){return screenLive(id)?screen[id].value[m<8?m:m==8?9:11]:-1;}
int maxMetric(int m,int id){return m>=8?screen[id].value[m==8?10:12]:ceiling(m,id);}
uint32_t sampled[3]={};
int window(){return cfg[18]-48;}
int periods[]={270,1072,5358};
void sample(){
 for(int z=0;z<3;z++){
 if(millis()-sampled[z]<(uint32_t)periods[z])continue;
 sampled[z]=millis();
 for(int h=0;h<2;h++)for(int m=0;m<10;m++){
 int id=sourceFor(h,m),v=metric(id,m),top=maxMetric(m,id);
 history[z][h][m][cursor[z]]=v<0?255:top<=0?0:min(100,v*100/top);
 }
 cursor[z]=(cursor[z]+1)%113;
 }}
