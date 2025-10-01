document.addEventListener('DOMContentLoaded', function() {
    document.querySelectorAll('.nav-link').forEach(link => {
        link.addEventListener('click', (e) => {
            e.preventDefault();
            document.querySelectorAll('.page').forEach(page => {
                page.style.display = 'none';
            });
            const target = document.querySelector(link.getAttribute('href'));
            if(target) target.style.display = 'block';
        });
    });

    document.querySelectorAll('.poem-title').forEach(title => {
  title.addEventListener('click', () => {
    const content = title.nextElementSibling;
    if (!content) return;

    if (content.style.display === 'block') {
      content.style.display = 'none';
      title.querySelector('span:last-child').textContent = '▼';
    } else {
      content.style.display = 'block';
      title.querySelector('span:last-child').textContent = '▲';
    }
  });
});

    document.querySelector('#home').style.display = 'block';
});

function searchPoems() {
  const query = document.getElementById('search-input').value.trim().toLowerCase();
  const poems = document.querySelectorAll('#poems .poem');

  if (!query) {
    poems.forEach(poem => poem.style.display = 'block');
    return;
  }

  poems.forEach(poem => {
    const title = poem.querySelector('.poem-title span:first-child').textContent.toLowerCase();
    if (title.includes(query)) {
      poem.style.display = 'block';
    } else {
      poem.style.display = 'none';
    }
  });
}

document.getElementById('search-button').addEventListener('click', searchPoems);
document.getElementById('search-input').addEventListener('keydown', e => {
  if (e.key === 'Enter') {
    searchPoems();
  }
});

function searchCollections() {
  const query = document.getElementById('search-input-collections').value.trim().toLowerCase();
  const collections = document.querySelectorAll('#collections .poem');

  if (!query) {
    collections.forEach(collection => collection.classList.remove('hidden'));
    return;
  }

  collections.forEach(collection => {
    const title = collection.querySelector('.poem-title span:first-child').textContent.toLowerCase();
    if (title.includes(query)) {
      collection.classList.remove('hidden');
    } else {
      collection.classList.add('hidden');
    }
  });
}

document.getElementById('search-button-collections').addEventListener('click', searchCollections);
document.getElementById('search-input-collections').addEventListener('keydown', e => {
  if (e.key === 'Enter') {
    searchCollections();
  }
});

document.getElementById('scroll-down-btn').addEventListener('click', () => {
  document.querySelector('#target-section').scrollIntoView({ behavior: 'smooth' });
});

const loginForm = document.getElementById("login-form")
const registrationForm = document.getElementById("registration-form")

document.getElementById("register").addEventListener("click", () => {
  loginForm.style.display = "none";
  registrationForm.style.display = "block";

})

document.getElementById("logister").addEventListener("click", () => {
  registrationForm.style.display = "none";
  loginForm.style.display = "block"
})

document.getElementById("login-form").addEventListener("submit", async (e) => {
  e.preventDefault()

  let formData = new FormData(document.getElementById("login-form"))

  let response = await fetch("/login", {
    method: "POST",
    body: formData
  });

  let result = await response.json();

  if (result.success) {
    document.getElementById("personal-info").style.display = "none"
    document.getElementById("personal-page").style.display = "block"

    document.getElementById("user-email").innerText = result.email
    document.getElementById("user-role").innerText = result.role


  } else {
    alert(result.message)
  }
})

