"""Generate the LCD bitmap table for a local build."""
import sys
from PIL import Image, ImageFont, ImageDraw

sony = "--sony" in sys.argv
name = "Sony_Sketch_EF.ttf" if sony else "DejaVuSans-Bold.ttf"
font = ImageFont.truetype(name, 21 if sony else 15)
with open("src/glyphs.h", "w", encoding="ascii") as out:
    print("//", name, file=out)
    print("const uint8_t glyphs[][49]={", file=out)
    for n in range(32, 127):
        im = Image.new("L", (24, 16))
        ImageDraw.Draw(im).text((0, -4 if sony else -1), chr(n), font=font, fill=255)
        pixels = im.point(lambda x: 255 if x >= 95 else 0).convert("1").tobytes()
        row = [round(font.getlength(chr(n))), *pixels]
        print("{" + ",".join(map(str, row)) + "},", file=out)
    print("};", file=out)
