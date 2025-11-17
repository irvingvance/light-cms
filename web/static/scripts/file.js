function upload(input) {
    let file = input.files[0];
    if (file) {
        data = new FormData();
        data.append("file", file);
        data.append("CSRF", document.getElementById("csrf-field").value);
        fetch(
            "/admin/upload/post",
            {
                method: "POST",
                body: data
            }
        ).then(res => {
            if (!res.ok) {
                throw response;
            }
            return res.json();
        }
        ).then(data => {
            var curPos =
                document.getElementById("text-area").selectionStart;
            let x = $("#text-area").val();
            $("#text-area").val(
                x.slice(0, curPos) + `\n![img](${data["path"]})\n` + x.slice(curPos));
        }).catch(err => {
            alert("Failed to load the file");
        });
    }
}