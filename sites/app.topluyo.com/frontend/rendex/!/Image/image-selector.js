documenter.when("img[image-selector][src='']",function(){
  this.src='data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIGhlaWdodD0iMjRweCIgdmlld0JveD0iMCAtOTYwIDk2MCA5NjAiIHdpZHRoPSIyNHB4IiBmaWxsPSIjODg4Ij48cGF0aCBkPSJNNDgwLTI2MHE3NSAwIDEyNy41LTUyLjVUNjYwLTQ0MHEwLTc1LTUyLjUtMTI3LjVUNDgwLTYyMHEtNzUgMC0xMjcuNSA1Mi41VDMwMC00NDBxMCA3NSA1Mi41IDEyNy41VDQ4MC0yNjBabTAtODBxLTQyIDAtNzEtMjl0LTI5LTcxcTAtNDIgMjktNzF0NzEtMjlxNDIgMCA3MSAyOXQyOSA3MXEwIDQyLTI5IDcxdC03MSAyOVpNMTYwLTEyMHEtMzMgMC01Ni41LTIzLjVUODAtMjAwdi00ODBxMC0zMyAyMy41LTU2LjVUMTYwLTc2MGgxMjZsNzQtODBoMjQwbDc0IDgwaDEyNnEzMyAwIDU2LjUgMjMuNVQ4ODAtNjgwdjQ4MHEwIDMzLTIzLjUgNTYuNVQ4MDAtMTIwSDE2MFptMC04MGg2NDB2LTQ4MEg2MzhsLTczLTgwSDM5NWwtNzMgODBIMTYwdjQ4MFptMzIwLTI0MFoiLz48L3N2Zz4='
})

documenter.on("click","[image-selector]",function(){
  let type = this.attr("image-selector")
  let size = type.split(",")[1]
  let max = type.split(",")[2]
  type = type.split(",")[0]
  documenter.readImage().then(src=>{
    this.parent.classList.add("loading")

    Components.Image.resizeBase64Image(src,size).then(e=>{
      
      if( e.length/1024 > max ){
        this.parent.classList.remove("loading")
        return documenter.alert.error(Lang("file size great than $0kb",max))
      }
      //this.src = e
      Components.Image.fetch({group_id:Route.group_id,type:type}, Components.Image.base64ToBlob(e) ).then(e=>{
        this.parent.classList.remove("loading")
        if(e.status=="success"){
          this.next.value = e.data
          this.src  = e.data
        }else{
          documenter.alert.error(Lang(e.message))
        }
      })
    })
  })
})


Components.Image = {}

Components.Image.resizeBase64Image = function(base64, maxSize) {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => {
      let { width, height } = img;

      // Keep aspect ratio
      if (width > height) {
        if (width > maxSize) {
          height *= maxSize / width;
          width = maxSize;
        }
      } else {
        if (height > maxSize) {
          width *= maxSize / height;
          height = maxSize;
        }
      }

      // Draw to canvas
      const canvas = document.createElement("canvas");
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext("2d");
      ctx.drawImage(img, 0, 0, width, height);

      // Return base64
      resolve(canvas.toDataURL("image/webp", 0.85));
    };
    img.onerror = reject;
    img.src = base64;
  });
}

Components.Image.base64ToBlob = function(base64, contentType = "image/webp") {
  const byteString = atob(base64.split(",")[1]);
  const ab = new ArrayBuffer(byteString.length);
  const ia = new Uint8Array(ab);
  for (let i = 0; i < byteString.length; i++) {
    ia[i] = byteString.charCodeAt(i);
  }
  return new Blob([ab], { type: contentType });
}


Components.Image.fetch = function(data,blob) {
  const formData = new FormData();
  formData.append("file", blob, "file.webp");
  for(let key in data){
    formData.append(key,data[key])
  }

  return fetch(API_END_POINT+"!upload", {
    method: "POST",
    headers: {
      'Authorization': 'Bearer ' + Cookie.get("auth_session")
    },
    body: formData,
  }).then(e=>e.json())
}