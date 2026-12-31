function Set-LabLogonDeny($groupSID,[bool]$add){
 Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class LabGateLogonLimits {
 [StructLayout(LayoutKind.Sequential)] struct Obj { public int len; public IntPtr root, name; public uint attrs; public IntPtr sd,qos; }
 [StructLayout(LayoutKind.Sequential)] struct Str { public ushort len, max; public IntPtr buf; }
 [DllImport("advapi32.dll")] static extern uint LsaOpenPolicy(IntPtr sys,ref Obj attr,uint access,out IntPtr h);
 [DllImport("advapi32.dll")] static extern uint LsaAddAccountRights(IntPtr h,byte[] sid,Str[] list,uint count);
 [DllImport("advapi32.dll")] static extern uint LsaRemoveAccountRights(IntPtr h,byte[] sid,byte all,Str[] list,uint count);
 [DllImport("advapi32.dll")] static extern uint LsaClose(IntPtr h);
 public static void Set(byte[] sid,bool add){
  Obj attrs=new Obj();attrs.len=Marshal.SizeOf(attrs);IntPtr h;
  uint rc=LsaOpenPolicy(IntPtr.Zero,ref attrs,0x810,out h); if(rc!=0)throw new Exception("LSA open "+rc);
  string[] rights={"SeDenyInteractiveLogonRight","SeDenyRemoteInteractiveLogonRight","SeDenyBatchLogonRight","SeDenyServiceLogonRight"};
  Str[] list=new Str[rights.Length];
  try{
    for(int i=0;i<list.Length;i++){list[i].buf=Marshal.StringToHGlobalUni(rights[i]);list[i].len=(ushort)(2*rights[i].Length);list[i].max=(ushort)(list[i].len+2);}
    rc=add?LsaAddAccountRights(h,sid,list,(uint)list.Length):LsaRemoveAccountRights(h,sid,0,list,(uint)list.Length);
    if(rc!=0)throw new Exception("LSA rights "+rc);
  } finally {foreach(Str s in list)if(s.buf!=IntPtr.Zero)Marshal.FreeHGlobal(s.buf);LsaClose(h);}
 }
}
'@
 $bytes=New-Object byte[] $groupSID.BinaryLength
 $groupSID.GetBinaryForm($bytes,0)
 [LabGateLogonLimits]::Set($bytes,$add)

}
