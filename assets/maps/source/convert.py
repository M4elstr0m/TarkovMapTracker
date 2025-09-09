import os
import subprocess
import xml.etree.ElementTree as ET

INKSCAPE_PATH = r"C:\Program Files\Inkscape\bin\inkscape.exe"
TARGET_SIZE = 5000 

def get_svg_size(file_path):
    tree = ET.parse(file_path)
    root = tree.getroot()
    width = root.get("width")
    height = root.get("height")
    viewBox = root.get("viewBox")
    
    if width and height:
        width = float(width.replace("px",""))
        height = float(height.replace("px",""))
    elif viewBox:
        _, _, width, height = map(float, viewBox.split())
    else:
        width = height = TARGET_SIZE
    return width, height

for filename in os.listdir("."):
    if filename.lower().endswith(".svg"):
        width, height = get_svg_size(filename)
        
        scale_factor = TARGET_SIZE / max(width, height)
        
        export_width = int(width * scale_factor)
        export_height = int(height * scale_factor)
        
        output_file = f"{filename[:-4]}.png"
        subprocess.run([
            INKSCAPE_PATH,
            filename,
            "--export-type=png",
            f"--export-width={export_width}",
            f"--export-height={export_height}"
        ])
        print(f"Converted {filename} → {output_file} ({export_width}×{export_height})")
