package main

import (
 "bufio"
 "bytes"
 "errors"
 "fmt"
 "os"
 "sort"
 "strings"
)

// Xray Domain.Type: Substr=0, Regex=1, Domain=2, Full=3.
type geoDomain struct { raw []byte; key string }

func parseGeoDomain(data []byte) (geoDomain, error) {
 var d geoDomain
 var hasValue bool
 var value string
 var attributes []byte
 var typ uint64
 for off:=0; off<len(data); {
  f,err:=readField(data,&off); if err!=nil{return d,fmt.Errorf("domain: %w",err)}
  switch {
  case f.number==1 && f.wire==0:
   if f.value>3{return d,fmt.Errorf("unsupported domain type %d",f.value)}
   typ=f.value
  case f.number==2 && f.wire==2:
   if hasValue{return d,errors.New("duplicate domain value")}
   if len(f.bytes)==0{return d,errors.New("empty domain value")}
   value=string(f.bytes)
   hasValue=true
  case f.number==3 && f.wire==2:
   attributes=append(attributes,f.raw...)
  default: return d,fmt.Errorf("unsupported domain field %d (wire %d)",f.number,f.wire)
  }
 }
 if !hasValue{return d,errors.New("domain has no value")}
 d.raw=append([]byte(nil),data...)
 d.key=fmt.Sprintf("%d:%s:%x",typ,value,attributes)
 return d,nil
}

func parseGeoSite(data []byte) (string,[]geoDomain,error) {
 var code string; var hasCode bool; var domains []geoDomain
 for off:=0;off<len(data); {
  f,err:=readField(data,&off); if err!=nil{return "",nil,fmt.Errorf("GeoSite entry: %w",err)}
  switch {
  case f.number==1 && f.wire==2:
   if hasCode{return "",nil,errors.New("duplicate GeoSite code")}
   code=string(f.bytes); hasCode=true
  case f.number==2 && f.wire==2:
   d,err:=parseGeoDomain(f.bytes); if err!=nil{return "",nil,fmt.Errorf("group %q: %w",code,err)}
   domains=append(domains,d)
  default: return "",nil,fmt.Errorf("group %q has unsupported field %d (wire %d)",code,f.number,f.wire)
  }
 }
 if !hasCode || code=="" {return "",nil,errors.New("GeoSite entry has no code")}
 return code,domains,nil
}

func makeCustomDomain(line string) (geoDomain,error) {
 line=strings.TrimSpace(line)
 typ:=uint64(2) // Domain / RootDomain: domain and subdomains.
 value:=line
 if kind,rest,ok:=strings.Cut(line,":"); ok {
  switch strings.ToLower(kind) {
  case "keyword","substr": typ,value=0,rest
  case "regex": typ,value=1,rest
  case "domain","rootdomain","suffix": typ,value=2,rest
  case "full": typ,value=3,rest
  }
 }
 value=strings.TrimSpace(value)
 if value=="" || strings.ContainsAny(value," \t\r\n"){return geoDomain{},errors.New("empty value or whitespace")}
 if typ==2 || typ==3 {
  value=strings.TrimPrefix(strings.ToLower(value),".")
  if strings.Contains(value,"://") || strings.ContainsAny(value,"/:"){return geoDomain{},errors.New("expected a domain name, not a URL or address")}
 }
 var raw []byte
 raw=appendVarint(raw,uint64(1<<3)); raw=appendVarint(raw,typ)
 raw=appendBytesField(raw,2,[]byte(value))
 return geoDomain{raw:raw,key:fmt.Sprintf("%d:%s:",typ,value)},nil
}

func readCustomDomains(path string) ([]geoDomain,error) {
 file,err:=os.Open(path); if err!=nil{return nil,fmt.Errorf("open custom domains: %w",err)}
 defer file.Close()
 var result []geoDomain
 scanner:=bufio.NewScanner(file); lineNo:=0
 for scanner.Scan() {
  lineNo++; line:=strings.TrimSpace(scanner.Text())
  if line=="" || strings.HasPrefix(line,"#"){continue}
  d,err:=makeCustomDomain(line); if err!=nil{return nil,fmt.Errorf("%s:%d: %w",path,lineNo,err)}
  result=append(result,d)
 }
 if err:=scanner.Err(); err!=nil{return nil,err}
 return result,nil
}

func runGeoSite(args []string) {
 if len(args)!=2 && len(args)!=3 {fmt.Fprintln(os.Stderr,"usage: geoip-merge geosite INPUT.dat OUTPUT.dat [CUSTOM-DOMAINS.txt]"); os.Exit(2)}
 input,err:=os.ReadFile(args[0]); if err!=nil{fatal(err)}
 if len(input)==0{fatal(errors.New("source GeoSite file is empty"))}
 unique:=make(map[string]geoDomain); groups:=0; var sourceGroups [][]byte
 for off:=0;off<len(input); {
  f,err:=readField(input,&off); if err!=nil{fatal(fmt.Errorf("GeoSiteList: %w",err))}
  if f.number!=1 || f.wire!=2{fatal(fmt.Errorf("unsupported GeoSiteList field %d (wire %d)",f.number,f.wire))}
  code,domains,err:=parseGeoSite(f.bytes); if err!=nil{fatal(err)}
  groups++
  if code!="ALL" { sourceGroups=append(sourceGroups,append([]byte(nil),f.bytes...)) }
  for _,d:=range domains{unique[d.key]=d}
  fmt.Printf("Read group %-32s %d domains\n",code,len(domains))
 }
 if len(args)==3 {
  custom,err:=readCustomDomains(args[2]); if err!=nil{fatal(err)}
  for _,d:=range custom{unique[d.key]=d}
  fmt.Printf("Read custom domain rules: %d\n",len(custom))
 }
 if groups==0 || len(unique)==0{fatal(errors.New("no GeoSite groups or domains found"))}
 keys:=make([]string,0,len(unique)); for k:=range unique{keys=append(keys,k)}; sort.Strings(keys)
 var entry []byte
 entry=appendBytesField(entry,1,[]byte("ALL"))
 for _,k:=range keys{entry=appendBytesField(entry,2,unique[k].raw)}
 var output []byte
 for _,raw:=range sourceGroups { output=appendBytesField(output,1,raw) }
 output=appendBytesField(output,1,entry)
 var outGroups,outDomains,allGroups int
 for off:=0;off<len(output); {
  f,err:=readField(output,&off); if err!=nil || f.number!=1 || f.wire!=2{fatal(errors.New("generated GeoSiteList failed validation"))}
  code,domains,err:=parseGeoSite(f.bytes); if err!=nil{fatal(errors.New("generated GeoSite entry failed validation"))}
  outGroups++; if code=="ALL" { allGroups++; outDomains=len(domains) }
 }
 if outGroups!=len(sourceGroups)+1 || allGroups!=1 || outDomains!=len(unique) || outDomains==0{fatal(fmt.Errorf("output validation failed: groups=%d domains=%d unique=%d",outGroups,outDomains,len(unique)))}
 if err:=os.WriteFile(args[1],output,0644); err!=nil{fatal(err)}
 written,err:=os.ReadFile(args[1]); if err!=nil || !bytes.Equal(written,output){fatal(errors.New("written GeoSite output verification failed"))}
 fmt.Println("GeoSite conversion successful")
 fmt.Printf("Source groups: %d\nUnique domain rules: %d\nOutput categories: %d source categories + ALL\nOutput file: %s (%d bytes)\n",groups,len(unique),len(sourceGroups),args[1],len(output))
}
