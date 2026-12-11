#!/usr/bin/env python3
"""Builds the object warning model of PandoraOS 1.5 for the VRX Pro's NPU (RK3568).

YOLOv8n (Ultralytics, AGPL-3.0) at 512x288, cut before the detection head:
the six convolution outputs (box + class for 3 scales) go to the NPU, the
DFL decode and NMS run on the CPU in app/npu_detect.cpp.

Needs: ultralytics, onnx, rknn-toolkit2 2.5.0 (x86 PC), yolov8n.pt.
  python3 make_model.py yolov8n.pt cal.txt
cal.txt lists calibration pictures (512x288), one path per line. Use pictures
with people and cars in them: without objects the quantiser clips the class
outputs and every score comes out as 0.50.
Output: yolov8n-512x288-rk3568.rknn -> /usr/share/pandora/npu/ (or npu/ on the card).
"""
import sys, shutil
import onnx
from ultralytics import YOLO
from rknn.api import RKNN

pt, cal = sys.argv[1], sys.argv[2]

p = YOLO(pt).export(format='onnx', imgsz=(288, 512), opset=19, simplify=True)
shutil.move(p, 'full.onnx')

g = onnx.load('full.onnx')
outs = [(n.name, o) for n in g.graph.node if n.op_type == 'Conv' for o in n.output
        if any(f'/model.22/{k}.{i}/{k}.{i}.2/Conv' in n.name for k in ('cv2', 'cv3') for i in range(3))]
outs.sort(key=lambda x: ('cv3' in x[0], x[0]))   # 3 box outputs, then 3 class outputs
onnx.utils.extract_model('full.onnx', 'cut.onnx', ['images'], [o for _, o in outs])

r = RKNN(verbose=False)
r.config(mean_values=[[0, 0, 0]], std_values=[[255, 255, 255]], target_platform='rk3568',
         quantized_algorithm='normal')
assert r.load_onnx('cut.onnx') == 0
assert r.build(do_quantization=True, dataset=cal) == 0
assert r.export_rknn('yolov8n-512x288-rk3568.rknn') == 0
print('ok: yolov8n-512x288-rk3568.rknn')
