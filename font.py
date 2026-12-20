from PIL import Image,ImageFont,ImageDraw
f=ImageFont.truetype("Sony_Sketch_EF.ttf",21)
with open("src/glyphs.h","w") as out:
 print("// Sony Sketch EF 21 px\nconst uint8_t glyphs[][49]={",file=out)
 for n in range(32,127):
  im=Image.new("L",(24,16))
  ImageDraw.Draw(im).text((0,-4),chr(n),font=f,fill=255)
  print("{"+",".join(map(str,[round(f.getlength(chr(n)))]+list(im.point(lambda x:255 if x>=95 else 0).convert("1").tobytes())))+"},",file=out)
 print("};",file=out)
