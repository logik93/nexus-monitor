from PIL import Image,ImageFont,ImageDraw
import struct,gzip,sys
with gzip.open('agent/ui.atlas.gz','wb') as out:
 for i,(sz,bold) in enumerate([(12,0),(14,0),(14,1),(18,1),(24,1),(28,1)]):
  sony='--sony' in sys.argv and i==5
  ft=ImageFont.truetype('Sony_Sketch_EF.ttf' if sony else ('DejaVuSans-Bold.ttf' if bold else 'DejaVuSans.ttf'),36 if sony else sz)
  for ch in ''.join(map(chr,range(32,127)))+'ąćęłńóśźżĄĆĘŁŃÓŚŹŻ°•…–×↔−':
   w=max(1,round(ft.getlength(ch)))
   im=Image.new('L',(w+3,44))
   ImageDraw.Draw(im).text((0,-6 if sony else 0),ch,font=ft,fill=255)
   out.write(struct.pack('<IBB',ord(ch),i,w)+im.tobytes())
