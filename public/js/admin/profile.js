document.addEventListener("DOMContentLoaded", () => {
  // Logout handler
  document.getElementById("logoutBtn").addEventListener("click", async () => {
    try {
      const res = await fetch("/admin/logout", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
      });
      const json = await res.json();
      if (json.status === "success") {
        alert("✅ Logout berhasil");
        window.location.href = "/admin/signIn";
      } else {
        alert("❌ Logout gagal: " + json.message);
      }
    } catch (err) {
      console.error(err);
      alert("❌ Gagal koneksi ke server");
    }
  });
});
