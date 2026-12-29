"""konf.py - .config, auto.conf und autoconf.h ohne flex/bison: Zephyrs kconfiglib rechnet die Abhaengigkeiten. MODVERSIONS bleibt aus (genksyms braucht flex/bison), alle Module werden deshalb selbst gebaut."""
import os,sys,re,subprocess
sys.path.insert(0,'/work/zephyr-work/o8std/.local/zephyr/scripts/kconfig'); sys.dont_write_bytecode=True
L='/work/bau/cx10-naechste/linux-6.18.36'; os.chdir(L)
def aus(*a): return subprocess.check_output(a,text=True).strip()
cc='aarch64-linux-gnu-gcc'
gv=aus('./scripts/cc-version.sh',cc).split(); av=aus('./scripts/as-version.sh',cc).split(); lv=aus('./scripts/ld-version.sh','aarch64-linux-gnu-ld').split()
os.environ.update(srctree='.',SRCARCH='arm64',ARCH='arm64',KERNELVERSION='6.18.36',CC=cc,LD='aarch64-linux-gnu-ld',NM='aarch64-linux-gnu-nm',OBJCOPY='aarch64-linux-gnu-objcopy',HOSTCC='gcc',HOSTCXX='g++',RUSTC='rustc',BINDGEN='bindgen',PAHOLE='pahole',CC_VERSION_TEXT=aus(cc,'--version').split('\n')[0],CLANG_FLAGS='',CONFIG_='CONFIG_',KCONFIG_CONFIG='.config',RUSTC_VERSION_TEXT='',CROSS_COMPILE='aarch64-linux-gnu-')
import kconfiglib as K
k=K.Kconfig('Kconfig',warn=False); print(k.load_config('.config'))
for n,v in dict(MODVERSIONS='n').items(): k.syms[n].set_value(v)
for n in sys.argv[1:]:
    a,b=n.split('='); k.syms[a].set_value(b)
print(k.write_config('.config')); os.makedirs('include/config',exist_ok=True); os.makedirs('include/generated',exist_ok=True)
k.write_autoconf('include/generated/autoconf.h')
k.sync_deps('include/config')
s=open('include/config/auto.conf').read(); s=re.sub(r'(?m)^CONFIG_DTC=y\n','',s); s=re.sub(r'(?m)^(CONFIG_\w+)="(.*)"$',r'\1=\2',s); open('include/config/auto.conf','w').write(s)
open('include/config/auto.conf.cmd','w').write('')
open('include/generated/rustc_cfg','w').write('')
for n in 'BACKLIGHT_PWM GPIO_SYSFS DRM_PANEL_ASCENT_F401_BT1120 RTC_DRV_PCF8563 MODVERSIONS DRM_ARTOSYN MMC_DW GCC_VERSION AS_VERSION LD_VERSION ARM64_PTR_AUTH SHADOW_CALL_STACK INITRAMFS_SOURCE LOCALVERSION FPVOS_AR9311 WERROR'.split():
    print(n,k.syms[n].str_value if n in k.syms else '?')
