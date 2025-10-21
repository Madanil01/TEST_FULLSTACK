<script setup>
import { ref, watchEffect } from "vue";
import BASE_HOST from "./api/api_base";
import axios from "axios";
import Form from "./components/users/Form.vue";
const dataUser = ref([]);
const userEdit = ref({});
const getUser = async () => {
  try {
    const rsp = await axios.get(`${BASE_HOST}/users/`);
    console.log(rsp.data.data);
    dataUser.value = rsp.data.data;
  } catch (error) {
    console.log(error);
  }
};
watchEffect(() => {
  getUser();
});
const handleAddUser = async () => {
  console.log("submitForm event emitted");
  try {
    await getUser(); // refresh table
  } catch (err) {
    console.error("Failed to add user:", err);
  }
};

const handleEditUser = async (user) => {
  userEdit.value = user;
};

const handleDeleteUser = async (id) => {
  // ✅ Konfirmasi sebelum hapus
  const confirmDelete = window.confirm("Are you sure you want to delete this user?")

  if (!confirmDelete) {
    // Kalau user tekan "Cancel"
    return
  }

  try {
    await axios.delete(`${BASE_HOST}/users/${id}`)
    await getUser() // refresh table
    alert("✅ User deleted successfully") // opsional feedback
  } catch (err) {
    console.error("Failed to delete user:", err)
    alert("❌ Failed to delete user")
  }
}
</script>

<template>
  <div class="page">
    <Form @submitForm="handleAddUser" :userEdit="userEdit" />

    <h1>👤 User List</h1>

    <!-- Loader -->
    <div v-if="loading" class="loading">Loading users...</div>

    <!-- Error -->

    <div v-else-if="error" class="error">{{ error }}</div>

    <!-- Table -->

    <table v-else class="user-table">
      <thead>
        <tr>
          <th>No</th>
          <th>Name</th>
          <th>Email</th>
          <th>Created At</th>
          <th>Action</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(user, index) in dataUser" :key="user.id">
          <td>{{ index + 1 }}</td>
          <td>{{ user.Name }}</td>
          <td>{{ user.Email }}</td>
          <td>
            {{ new Date(user.CreatedAt || user.created_at).toLocaleString() }}
          </td>
          <td>
            <button @click="handleEditUser(user)">EDIT</button>
            <button @click="handleDeleteUser(user.ID)">DELETE</button>
          </td>
        </tr>
        <tr v-if="dataUser.length === 0">
          <td colspan="4" style="text-align: center">No data available</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
  transition: filter 300ms;
}
.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}
.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>
