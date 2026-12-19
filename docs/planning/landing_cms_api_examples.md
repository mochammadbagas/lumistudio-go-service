# Contoh Endpoint API & Dummy JSON Response: Landing Page CMS

**Document Type:** API Contract & Sample JSON Payloads (Draft)  
**Referensi Arsitektur:** [landing_cms_development_plan.md](file:///c:/Users/mmdbc/Development/Professional/Clients/LUMI%20Std/lumistudio-go-service/docs/planning/landing_cms_development_plan.md)  
**Target Service:** `lumistudio-go-service`

> Seluruh format response di bawah ini mengikuti standar `internal/utils/response.go` (`utils.JSON`, `utils.ErrorResponse`) dan `internal/utils/pagination.go` (`utils.PaginatedResponse`), serta menggunakan **ULID (`CHAR(26)`)** untuk `id`.

---

## 1. Public Endpoints (`/api/v1/...`)

### 1.1. `GET /api/v1/landing`

Mengembalikan seluruh data konten landing page dalam **1 request** (di-cache di memory selama 30 detik dengan header `Cache-Control: public, max-age=30`).

> **Catatan _Single Source of Truth_:** Pada response ini, `footerSection.summary` & `footerSection.copyright` serta `ctaSection.email` otomatis diambil oleh `LandingAggregatorService` dari modul `settings` (`site_profile` dan `social_links`), sementara `footerSection.columns` diambil dari `landing_sections` (`footer_section`).

**Response `200 OK`:**

```json
{
  "hero": {
    "eyebrow": "Creative & Digital Agency",
    "headlinePrefix": "Pop Up Your",
    "headlineHighlight": "Brand",
    "headlineSuffix": "In Digital World",
    "subtitle": "Helping ambitious brands stand out through bold visual storytelling, social media strategy, and impactful design.",
    "primaryCtaLabel": "Start a Project",
    "secondaryCtaLabel": "Explore Works",
    "mascotImageUrl": "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp",
    "mascotAlt": "Lumi Studio Mascot"
  },
  "about": {
    "eyebrow": "Elevate Your Brand with LUMI Studio",
    "statementPrefix": "Transforming Ideas into",
    "statementHighlight": "Impactful Designs",
    "statementSuffix": "Explore how our innovative design solutions can enhance your brand's presence and captivate your audience through visually compelling narratives",
    "pillarsHeading": "What Makes Us Different?",
    "mascotImageUrl": "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp",
    "mascotAlt": "Lumi Studio Creative Visual",
    "whyChooseItems": [
      {
        "key": "expertise",
        "title": "Expertise",
        "description": "LUMI is very expertise in emerging and mid-sized brands built for entrepreneurs and businesses that don't have time.",
        "icon": "shield-check"
      },
      {
        "key": "budget-friendly",
        "title": "Budget Friendly",
        "description": "LUMI Studio delivers agency level creativity and high quality execution, but at a leaner, more efficient cost perfect for growing brands.",
        "icon": "dollar-sign"
      },
      {
        "key": "tailored",
        "title": "Tailored",
        "description": "We craft a digital presence that makes smaller brands look, feel, and perform like industry leaders.",
        "icon": "wand-sparkles"
      }
    ]
  },
  "founderProfile": {
    "name": "Milzam Ghazian Alhazmi",
    "role": "Founder & Creative Director",
    "location": "Jakarta / Global",
    "photoUrl": "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=1200&q=80",
    "quotePrefix": "We turn ambitious ideas into",
    "quoteHighlight": "impactful digital stories",
    "quoteSuffix": "that help brands pop up and stay remembered.",
    "bioPrimary": "With over 7 years of hands-on experience across branding, social media direction, and digital campaigns, our founder built Lumi to bridge expressive design with real commercial growth.",
    "bioSecondary": "Having partnered with emerging local favorites and international brands across fintech, luxury fashion, and F&B, he leads every project with sharp visual intuition and collaborative clarity.",
    "credentials": [
      {
        "title": "Google Indonesia",
        "subtitle": "Google For Your Business",
        "issuedAt": "Issued Oct 2019",
        "logoUrl": "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?auto=format&fit=crop&w=400&h=400&q=80"
      },
      {
        "title": "Indonesian Ministry of Communication and Digital Affairs",
        "subtitle": "Informatics Change Agent",
        "issuedAt": "Issued April 2016",
        "logoUrl": "https://images.unsplash.com/photo-1550684848-fac1c5b4e853?auto=format&fit=crop&w=400&h=400&q=80"
      },
      {
        "title": "Indonesian Professional Certification Authority",
        "subtitle": "Media Relation Officer",
        "issuedAt": "Issued Oct 2021",
        "logoUrl": "https://images.unsplash.com/photo-1579783902614-a3fb3927b6a5?auto=format&fit=crop&w=400&h=400&q=80"
      }
    ]
  },
  "servicesSection": {
    "eyebrow": "Our Services",
    "title": "Creative & Digital Solutions",
    "subtitle": "Thoughtful design, social direction, and campaigns crafted to help brands stand out.",
    "cards": [
      {
        "key": "social-media-management",
        "title": "Social Media Management",
        "description": "End-to-end Instagram, TikTok, and social channel direction—from monthly content pillars and copywriting to cohesive feed curation.",
        "imageUrl": "https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?auto=format&fit=crop&w=1000&q=80"
      },
      {
        "key": "video-production",
        "title": "Video & Reels Production",
        "description": "High-retention short-form Reels, product films, and motion edits crafted to capture attention within the first three seconds.",
        "imageUrl": "https://images.unsplash.com/photo-1471341971476-ae15ff5dd4ea?auto=format&fit=crop&w=1000&q=80"
      },
      {
        "key": "digital-strategy",
        "title": "Digital Campaign Strategy",
        "description": "Integrated launch roadmaps and creative campaign direction engineered to amplify reach and drive measurable growth.",
        "imageUrl": "https://images.unsplash.com/photo-1558655146-d09347e92766?auto=format&fit=crop&w=1000&q=80"
      },
      {
        "key": "brand-identity",
        "title": "Branding & Visual Identity",
        "description": "Distinctive logos, brand guidelines, packaging systems, and visual storytelling that set your business apart.",
        "imageUrl": "https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=1000&q=80"
      },
      {
        "key": "web-design",
        "title": "Web Design & Development",
        "description": "Fast, responsive landing pages and digital flagships designed to convert visitors into loyal customers.",
        "imageUrl": "https://images.unsplash.com/photo-1498050108023-c5249f4df085?auto=format&fit=crop&w=1000&q=80"
      },
      {
        "key": "performance-ads",
        "title": "Social Media Ads",
        "description": "Thumb-stopping ad creatives paired with data-backed Meta and TikTok media buying to maximize ROAS and qualified leads.",
        "imageUrl": "https://images.unsplash.com/photo-1455849318743-b2233052fcff?auto=format&fit=crop&w=1000&q=80"
      }
    ]
  },
  "numbersSection": {
    "eyebrow": "Us In Numbers",
    "title": "Consistent Craft Over Time",
    "items": [
      {
        "key": "projects",
        "figure": "675",
        "suffix": "+",
        "label": "Projects Completed",
        "sublabel": "Branding, social ecosystems, and digital campaigns shipped."
      },
      {
        "key": "years",
        "figure": "07",
        "suffix": "yrs",
        "label": "Creative Experience",
        "sublabel": "Building distinctive digital brands consistently since 2019."
      },
      {
        "key": "team",
        "figure": "10",
        "suffix": "+",
        "label": "Creative Specialists",
        "sublabel": "Art directors, strategists, editors, and visual storytellers."
      }
    ],
    "ambientImages": [
      {
        "slot": "1",
        "url": "https://images.unsplash.com/photo-1558655146-d09347e92766?auto=format&fit=crop&w=600&q=80",
        "alt": "Creative studio visual"
      },
      {
        "slot": "2",
        "url": "https://images.unsplash.com/photo-1455849318743-b2233052fcff?auto=format&fit=crop&w=600&q=80",
        "alt": "Creative agency studio atmosphere"
      }
    ]
  },
  "workflowSection": {
    "eyebrow": "Workflow",
    "title": "Explore Our Workflow Steps",
    "steps": [
      {
        "number": "01",
        "title": "Brief & Discovery",
        "subtitle": "Aligning Vision & Goals",
        "description": "We dive deep into your brand story, audience behavior, competitors, and growth targets to establish a clear creative brief and strategic direction.",
        "align": "left"
      },
      {
        "number": "02",
        "title": "Creative Execution",
        "subtitle": "Design, Content & Production",
        "description": "Our creative team translates strategy into cohesive visual systems, scroll-stopping social feeds, motion assets, and conversion-focused touchpoints.",
        "align": "right"
      },
      {
        "number": "03",
        "title": "Delivery & Optimization",
        "subtitle": "Launch, Measure & Scale",
        "description": "We finalize every deliverable with precision, launch seamlessly across digital channels, and refine performance using real engagement insights.",
        "align": "left"
      }
    ]
  },
  "projectsSection": {
    "introEyebrow": "Check Our Latest Works",
    "introDescription": "Selected brand transformations, social media visual systems, and digital campaigns crafted to help ambitious businesses pop up in their market.",
    "archiveEyebrow": "Selected Archive • 675+ Works",
    "archiveTitle": "View More Portfolio",
    "archiveDescription": "Explore our curated deck of brand identities, social media visual systems, and digital campaigns tailored to your industry.",
    "archiveCtaLabel": "Request Full Deck",
    "archiveSpecs": [
      { "label": "Format", "value": "45-Page PDF Deck" },
      { "label": "Archive Scope", "value": "35+ Case Studies" },
      { "label": "Delivery", "value": "Direct to Email" }
    ]
  },
  "featuredProjects": [
    {
      "id": "01JFG0PROJECT0000000000001",
      "slug": "legacy-funded-markets",
      "name": "LEGACY FUNDED MARKETS",
      "tagline": "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
      "category": "Social Media Design / Fintech & Prop Trading",
      "year": "2026",
      "summary": "Legacy Funded Markets is a modern proprietary trading firm empowering forex, gold, and indices traders worldwide. We crafted a sharp, high-contrast dark emerald and gold visual identity tailored for active trading communities.",
      "challenge": "The prop-trading and fintech space is saturated with generic templates that struggle to build credibility. Legacy Funded Markets needed authoritative, high-impact visuals that stood out instantly in traders’ feeds.",
      "solution": "We developed a bold visual system combining deep emerald lighting, metallic gold accents, clear payout & challenge breakdowns, and cinematic trader spotlights across Instagram feeds and ad creatives.",
      "deliverables": [
        "Social Media Art Direction",
        "Instagram Feed System",
        "Promotional Key Visuals",
        "Ad Creatives",
        "Trader Spotlight Templates"
      ],
      "metrics": [
        { "label": "Engagement Lift", "value": "+148%" },
        { "label": "Assets Delivered", "value": "120+" },
        { "label": "Ad CTR Boost", "value": "2.6x" }
      ],
      "bannerMediaId": "01M9RAQESYX8DC4PDJEH6DGRYQ",
      "bannerUrl": "https://media.lumistd.com/01M9RAQESYX8DC4PDJEH6DGRYQ.webp",
      "mobileBannerMediaId": "01M9RARZ2TETM76TTBY4PEX7GZ",
      "mobileBannerUrl": "https://media.lumistd.com/01M9RARZ2TETM76TTBY4PEX7GZ.webp"
    },
    {
      "id": "01JFG0PROJECT0000000000002",
      "slug": "luxury-rerent",
      "name": "LUXURY RERENT",
      "tagline": "Editorial high-fashion social direction for a curated designer bag rental platform.",
      "category": "Social Media Management / Luxury Fashion",
      "year": "2026",
      "summary": "Luxury reRent makes iconic designer handbags and luxury accessories accessible through curated rentals. We elevated their Instagram presence into an airy, magazine-grade luxury showcase.",
      "challenge": "Renting high-value designer items requires instant brand trust and unmistakable aesthetic polish—ordinary catalog layouts failed to convey authenticity and luxury aspiration.",
      "solution": "We re-architected the feed with crisp minimalist framing, editorial typography overlays, styling lookbooks, and clear rental-flow highlights that make browsing effortless.",
      "deliverables": [
        "Editorial Feed Curation",
        "Luxury Typography System",
        "Product Lookbook Layouts",
        "Story & Reels Direction"
      ],
      "metrics": [
        { "label": "Rental Inquiries", "value": "+92%" },
        { "label": "Profile Visits", "value": "+175%" },
        { "label": "Repeat Renters", "value": "54%" }
      ],
      "bannerMediaId": "01JFG0MEDIA0PROJ20BANNER01",
      "bannerUrl": "https://images.unsplash.com/photo-1515886657613-9f3515b0c78f?auto=format&fit=crop&w=1920&h=1080&q=80",
      "mobileBannerMediaId": "01JFG0MEDIA0PROJ20MOB00001",
      "mobileBannerUrl": "https://images.unsplash.com/photo-1509631179647-0177331693ae?auto=format&fit=crop&w=1080&h=1920&q=80"
    },
    {
      "id": "01JFG0PROJECT0000000000003",
      "slug": "hippo-standard-indonesia",
      "name": "HIPPO STANDARD INDONESIA",
      "tagline": "Fresh botanical brand storytelling & social content for modern Indonesian families.",
      "category": "Brand Content & Campaign / Consumer Goods",
      "year": "2026",
      "summary": "Hippo Standard Indonesia brings trusted, gentle personal and household care products to families across Indonesia. We designed a bright, approachable visual language that highlights product purity and everyday joy.",
      "challenge": "Connecting with young parents and modern households required moving away from dated FMCG graphics toward warm, trustworthy, and shareable digital content.",
      "solution": "We crafted clean botanical-inspired product grids, crisp benefit callouts, lifestyle photography treatments, and educational carousels optimized for Instagram and marketplace discovery.",
      "deliverables": [
        "Social Media Visual Identity",
        "Product Campaign Graphics",
        "Educational Carousels",
        "Marketplace Banner Kit"
      ],
      "metrics": [
        { "label": "Organic Reach", "value": "+210%" },
        { "label": "Save & Share Rate", "value": "3.4x" },
        { "label": "Campaign Recall", "value": "89%" }
      ],
      "bannerMediaId": "01JFG0MEDIA0PROJ30BANNER01",
      "bannerUrl": "https://images.unsplash.com/photo-1550684848-fac1c5b4e853?auto=format&fit=crop&w=1920&h=1080&q=80",
      "mobileBannerMediaId": "01JFG0MEDIA0PROJ30MOB00001",
      "mobileBannerUrl": "https://images.unsplash.com/photo-1558591710-4b4a1ae0f04d?auto=format&fit=crop&w=1080&h=1920&q=80"
    }
  ],
  "deckSection": {
    "eyebrow": "Private Portfolio Deck",
    "titlePrefix": "Inside Our",
    "titleHighlight": "2026",
    "titleSuffix": "Studio Deck",
    "description": "A curated 45-page PDF showcasing our latest brand transformations, social systems, and campaign results.",
    "highlights": [
      "35+ full visual identity & feed transformations",
      "Before-after metrics & campaign ROAS breakdowns",
      "Retainer scope & creative production timeline"
    ],
    "formatLabel": "PDF • 45 Pages",
    "updatedLabel": "Updated Q2 2026",
    "formEyebrow": "Portfolio Access",
    "formTitle": "Request Full Deck",
    "formDescription": "Enter your details to unlock our private PDF portfolio curated for your industry.",
    "submitLabel": "Send Full Deck to Email",
    "timelineOptions": [
      "Immediate (Within 2 Weeks)",
      "1 – 2 Months",
      "3 – 6 Months",
      "Exploratory / Flexible"
    ],
    "confirmationEyebrow": "Email Terkirim",
    "confirmationTitle": "Portfolio Deck Telah Dikirim!",
    "spamNoticeTitle": "Tidak ada di kotak masuk?",
    "spamNoticeBody": "Silakan periksa folder Spam atau Junk pada email Anda apabila pesan belum terlihat di Inbox.",
    "closeLabel": "Mengerti, Tutup"
  },
  "clientsSection": {
    "eyebrow": "Our Clients",
    "title": "Brands That Pop Up With Us",
    "subtitle": "Trusted by growing and established brands across F&B, lifestyle, and digital ventures.",
    "partnerCountLabel": "27+ Partner Brands",
    "groups": [
      {
        "key": "food-beverage",
        "category": "Food & Beverage",
        "brands": [
          {
            "key": "kopi-nala",
            "name": "Kopi Nala",
            "tag": "Coffee Roastery",
            "logoUrl": null
          },
          {
            "key": "bakmi-karsa",
            "name": "Bakmi Karsa",
            "tag": "Artisan Culinary",
            "logoUrl": null
          },
          {
            "key": "sora-matcha",
            "name": "Sora Matcha",
            "tag": "Tea House",
            "logoUrl": null
          },
          {
            "key": "bite-and-co",
            "name": "Bite & Co.",
            "tag": "Bakery & Pastry",
            "logoUrl": null
          },
          {
            "key": "dapur-rantau",
            "name": "Dapur Rantau",
            "tag": "Indonesian Dining",
            "logoUrl": null
          },
          {
            "key": "gula-aren-lab",
            "name": "Gula Aren Lab",
            "tag": "Beverage Brand",
            "logoUrl": null
          },
          {
            "key": "mochi-bliss",
            "name": "Mochi Bliss",
            "tag": "Dessert Bar",
            "logoUrl": null
          },
          {
            "key": "sambal-jawara",
            "name": "Sambal Jawara",
            "tag": "Packaged F&B",
            "logoUrl": null
          },
          {
            "key": "teras-bistro",
            "name": "Teras Bistro",
            "tag": "All-Day Cafe",
            "logoUrl": null
          }
        ]
      },
      {
        "key": "fashion-lifestyle",
        "category": "Fashion & Lifestyle",
        "brands": [
          {
            "key": "luxury-rerent",
            "name": "Luxury reRent",
            "tag": "Designer Rental",
            "logoUrl": null
          },
          {
            "key": "hippo-standard",
            "name": "Hippo Standard",
            "tag": "Family Care",
            "logoUrl": null
          },
          {
            "key": "vela-studio",
            "name": "Vela Studio",
            "tag": "Modest Wear",
            "logoUrl": null
          },
          {
            "key": "kala-footwear",
            "name": "Kala Footwear",
            "tag": "Local Sneakers",
            "logoUrl": null
          },
          {
            "key": "sera-botanicals",
            "name": "Sera Botanicals",
            "tag": "Skincare",
            "logoUrl": null
          },
          {
            "key": "nusa-living",
            "name": "Nusa Living",
            "tag": "Home Decor",
            "logoUrl": null
          },
          {
            "key": "aurelia-jewels",
            "name": "Aurelia Jewels",
            "tag": "Fine Accessories",
            "logoUrl": null
          },
          {
            "key": "monokrom-id",
            "name": "Monokrom ID",
            "tag": "Streetwear",
            "logoUrl": null
          },
          {
            "key": "loom-and-linen",
            "name": "Loom & Linen",
            "tag": "Apparel",
            "logoUrl": null
          }
        ]
      },
      {
        "key": "fintech-others",
        "category": "Fintech & Others",
        "brands": [
          {
            "key": "legacy-funded",
            "name": "Legacy Funded",
            "tag": "Prop Trading",
            "logoUrl": "https://storage.googleapis.com/pr-newsroom-wp/1/2023/05/Spotify_Primary_Logo_RGB_Green.png"
          },
          {
            "key": "finedge-asia",
            "name": "FinEdge Asia",
            "tag": "Wealth Tech",
            "logoUrl": "https://upload.wikimedia.org/wikipedia/commons/0/05/Facebook_Logo_%282019%29.png"
          },
          {
            "key": "karya-properti",
            "name": "Karya Properti",
            "tag": "Real Estate",
            "logoUrl": "https://storage.googleapis.com/pr-newsroom-wp/1/2023/05/Spotify_Full_Logo_RGB_Green.png"
          },
          {
            "key": "medika-care",
            "name": "Medika Care",
            "tag": "Health Clinic",
            "logoUrl": "https://images.unsplash.com/photo-1557672172-298e090bd0f1?auto=format&fit=crop&w=1000&q=80"
          },
          {
            "key": "ruang-belajar",
            "name": "Ruang Belajar",
            "tag": "EdTech",
            "logoUrl": null
          },
          {
            "key": "velo-logistics",
            "name": "Velo Logistics",
            "tag": "Supply Chain",
            "logoUrl": null
          },
          {
            "key": "aksara-legal",
            "name": "Aksara Legal",
            "tag": "Advisory",
            "logoUrl": null
          },
          {
            "key": "nusantara-auto",
            "name": "Nusantara Auto",
            "tag": "Automotive",
            "logoUrl": null
          },
          {
            "key": "sinar-energi",
            "name": "Sinar Energi",
            "tag": "Clean Tech",
            "logoUrl": null
          }
        ]
      }
    ]
  },
  "ctaSection": {
    "eyebrow": "Start a Project",
    "headlinePrefix": "Ready to make your",
    "headlineHighlight": "brand",
    "headlineSuffix": "pop up in the digital world?",
    "description": "Tell us about your goals and timeline. Our team will craft a tailored creative direction for your brand.",
    "primaryCtaLabel": "Start a Project",
    "email": "hello@lumi.agency"
  },
  "footerSection": {
    "summary": "Creative & digital agency helping brands pop up in the digital world through high-impact design, social media management, and strategic campaigns.",
    "copyright": "© 2026 Lumi Creative Agency. All rights reserved.",
    "columns": [
      {
        "title": "Navigation",
        "links": [
          { "label": "Home", "href": "#hero" },
          { "label": "About", "href": "#about" },
          { "label": "Founder", "href": "#founder" },
          { "label": "Services", "href": "#services" },
          { "label": "Workflow", "href": "#workflow" },
          { "label": "Work", "href": "#projects" },
          { "label": "Clients", "href": "#clients" }
        ]
      },
      {
        "title": "Featured Work",
        "links": [
          { "label": "Legacy Funded Markets", "href": "#projects" },
          { "label": "Luxury reRent", "href": "#projects" },
          { "label": "Hippo Standard Indonesia", "href": "#projects" }
        ]
      },
      {
        "title": "Services",
        "links": [
          { "label": "Social Media Management", "href": "#services" },
          { "label": "Video & Reels Production", "href": "#services" },
          { "label": "Branding & Visual Identity", "href": "#services" }
        ]
      }
    ]
  }
}
```

---

### 1.2. `GET /api/v1/projects?page=1&limit=10&featured=true`

Mengikuti `utils.PaginatedResponse` (`data` + `pagination`).

**Response `200 OK`:**

```json
{
  "data": [
    {
      "id": "01JFG0PROJECT0000000000001",
      "slug": "legacy-funded-markets",
      "name": "LEGACY FUNDED MARKETS",
      "tagline": "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
      "category": "Social Media Design / Fintech & Prop Trading",
      "year": "2026",
      "bannerUrl": "https://media.lumistd.com/01M9RAQESYX8DC4PDJEH6DGRYQ.webp",
      "mobileBannerUrl": "https://media.lumistd.com/01M9RARZ2TETM76TTBY4PEX7GZ.webp",
      "isFeatured": true
    },
    {
      "id": "01JFG0PROJECT0000000000002",
      "slug": "luxury-rerent",
      "name": "LUXURY RERENT",
      "tagline": "Editorial high-fashion social direction for a curated designer bag rental platform.",
      "category": "Social Media Management / Luxury Fashion",
      "year": "2026",
      "bannerUrl": "https://images.unsplash.com/photo-1515886657613-9f3515b0c78f?auto=format&fit=crop&w=1920&h=1080&q=80",
      "mobileBannerUrl": "https://images.unsplash.com/photo-1509631179647-0177331693ae?auto=format&fit=crop&w=1080&h=1920&q=80",
      "isFeatured": true
    },
    {
      "id": "01JFG0PROJECT0000000000003",
      "slug": "hippo-standard-indonesia",
      "name": "HIPPO STANDARD INDONESIA",
      "tagline": "Fresh botanical brand storytelling & social content for modern Indonesian families.",
      "category": "Brand Content & Campaign / Consumer Goods",
      "year": "2026",
      "bannerUrl": "https://images.unsplash.com/photo-1550684848-fac1c5b4e853?auto=format&fit=crop&w=1920&h=1080&q=80",
      "mobileBannerUrl": "https://images.unsplash.com/photo-1558591710-4b4a1ae0f04d?auto=format&fit=crop&w=1080&h=1920&q=80",
      "isFeatured": true
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total_items": 3,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

---

### 1.3. `GET /api/v1/projects/legacy-funded-markets`

Mengembalikan detail lengkap 1 project berdasarkan `slug`.

**Response `200 OK`:**

```json
{
  "id": "01JFG0PROJECT0000000000001",
  "slug": "legacy-funded-markets",
  "name": "LEGACY FUNDED MARKETS",
  "tagline": "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
  "category": "Social Media Design / Fintech & Prop Trading",
  "year": "2026",
  "summary": "Legacy Funded Markets is a modern proprietary trading firm empowering forex, gold, and indices traders worldwide. We crafted a sharp, high-contrast dark emerald and gold visual identity tailored for active trading communities.",
  "challenge": "The prop-trading and fintech space is saturated with generic templates that struggle to build credibility. Legacy Funded Markets needed authoritative, high-impact visuals that stood out instantly in traders’ feeds.",
  "solution": "We developed a bold visual system combining deep emerald lighting, metallic gold accents, clear payout & challenge breakdowns, and cinematic trader spotlights across Instagram feeds and ad creatives.",
  "deliverables": [
    "Social Media Art Direction",
    "Instagram Feed System",
    "Promotional Key Visuals",
    "Ad Creatives",
    "Trader Spotlight Templates"
  ],
  "metrics": [
    { "label": "Engagement Lift", "value": "+148%" },
    { "label": "Assets Delivered", "value": "120+" },
    { "label": "Ad CTR Boost", "value": "2.6x" }
  ],
  "bannerMediaId": "01M9RAQESYX8DC4PDJEH6DGRYQ",
  "bannerUrl": "https://media.lumistd.com/01M9RAQESYX8DC4PDJEH6DGRYQ.webp",
  "mobileBannerMediaId": "01M9RARZ2TETM76TTBY4PEX7GZ",
  "mobileBannerUrl": "https://media.lumistd.com/01M9RARZ2TETM76TTBY4PEX7GZ.webp",
  "isFeatured": true,
  "status": "published",
  "createdAt": "2026-12-13T17:00:00Z",
  "updatedAt": "2026-12-13T17:00:00Z"
}
```

---

### 1.4. `POST /api/v1/deck-requests`

Rate-limited per IP. Menyimpan data lead ke tabel `deck_requests`, mengirim email berisi link download PDF Portfolio Deck ke visitor via `mailer`, dan mengirim notifikasi lead baru ke email studio.

**Request Body:**

```json
{
  "name": "Nadia Kusuma",
  "email": "nadia@company.com",
  "company": "Brand Indonesia",
  "timeline": "1 – 2 Months"
}
```

**Response `201 Created`:**

```json
{
  "id": "01JFG0DECKREQ0000000000001",
  "message": "Portfolio deck link has been sent to your email."
}
```

---

## 2. Admin CMS Endpoints (`/api/v1/admin/...`)

Seluruh endpoint di bawah ini memerlukan header `Authorization: Bearer <access_token>` dan permission RBAC yang sesuai.

### 2.1. Landing Sections (`landing.read` / `landing.manage`)

> **Catatan:** `footerSection.summary`, `footerSection.copyright`, serta `ctaSection.email` tidak dikelola di endpoint ini karena bersumber tunggal dari `PUT /api/v1/admin/settings/site_profile` dan `PUT /api/v1/admin/settings/social_links`. Section `footer_section` di `landing_sections` hanya menyimpan `columns[]`.

#### `GET /api/v1/admin/landing/sections`

Meniru pola `GET /api/v1/admin/settings` (`[]SectionItem`).

```json
[
  {
    "key": "hero",
    "value": {
      "eyebrow": "Creative & Digital Agency",
      "headlinePrefix": "Pop Up Your",
      "headlineHighlight": "Brand",
      "headlineSuffix": "In Digital World",
      "subtitle": "Helping ambitious brands stand out through bold visual storytelling, social media strategy, and impactful design.",
      "primaryCtaLabel": "Start a Project",
      "secondaryCtaLabel": "Explore Works",
      "mascotImageUrl": "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp",
      "mascotAlt": "Lumi Studio Mascot"
    },
    "updated_at": "2026-12-13T17:00:00Z"
  },
  {
    "key": "cta_section",
    "value": {
      "eyebrow": "Start a Project",
      "headlinePrefix": "Ready to make your",
      "headlineHighlight": "brand",
      "headlineSuffix": "pop up in the digital world?",
      "description": "Tell us about your goals and timeline. Our team will craft a tailored creative direction for your brand.",
      "primaryCtaLabel": "Start a Project"
    },
    "updated_at": "2026-12-13T17:00:00Z"
  }
]
```

#### `POST /api/v1/admin/landing/hero/mascot`

Direct upload gambar mascot langsung ke `storage.Storage` (pola seperti `POST /api/v1/users/avatar` & `POST /api/v1/admin/settings/assets/{slot}`, tidak melalui tabel `media`).

**Request (`multipart/form-data`):**

- `file`: Gambar mascot (JPG/PNG/WEBP/GIF)

**Response `200 OK`:**

```json
{
  "mascotImageUrl": "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp"
}
```

#### `DELETE /api/v1/admin/landing/hero/mascot`

Menghapus file mascot dari `storage.Storage` dan mengosongkan `mascotImageUrl` pada section `hero`.

**Response `200 OK`:**

```json
{
  "message": "hero mascot deleted successfully"
}
```

#### `POST /api/v1/admin/landing/about/mascot`

Direct upload gambar mascot/visual section `about` langsung ke `storage.Storage` (pola seperti avatar).

**Request (`multipart/form-data`):**

- `file`: Gambar visual/mascot `about` (JPG/PNG/WEBP/GIF)

**Response `200 OK`:**

```json
{
  "mascotImageUrl": "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp"
}
```

#### `DELETE /api/v1/admin/landing/about/mascot`

Menghapus file mascot section `about` dari `storage.Storage` dan mengosongkan `mascotImageUrl`.

**Response `200 OK`:**

```json
{
  "message": "about mascot deleted successfully"
}
```

#### `POST /api/v1/admin/landing/founder/photo`

Direct upload foto founder langsung ke `storage.Storage` (pola seperti avatar).

**Request (`multipart/form-data`):**

- `file`: Foto founder (JPG/PNG/WEBP/GIF)

**Response `200 OK`:**

```json
{
  "photoUrl": "https://media.lumistd.com/landing/founder-photo-01JFG0.webp"
}
```

#### `DELETE /api/v1/admin/landing/founder/photo`

Menghapus foto founder dari `storage.Storage` dan mengosongkan `photoUrl`.

**Response `200 OK`:**

```json
{
  "message": "founder photo deleted successfully"
}
```

#### `POST /api/v1/admin/landing/ambient/{slot}`

Direct upload gambar ambient pada `numbers_section.ambientImages` per slot (`1`, `2`) langsung ke `storage.Storage`.

**Request (`multipart/form-data`):**

- `file`: Gambar ambient (JPG/PNG/WEBP/GIF)

**Response `200 OK`:**

```json
{
  "slot": "1",
  "url": "https://media.lumistd.com/landing/ambient-1-01JFG0.webp"
}
```

#### `DELETE /api/v1/admin/landing/ambient/{slot}`

Menghapus gambar ambient pada slot `1..2` dari `storage.Storage` dan mengosongkan `url` pada `numbers_section.ambientImages`.

**Response `200 OK`:**

```json
{
  "message": "ambient image deleted successfully"
}
```

#### `PUT /api/v1/admin/landing/sections/founder_profile`

**Request Body:**

```json
{
  "value": {
    "name": "Milzam Ghazian Alhazmi",
    "role": "Founder & Creative Director",
    "location": "Jakarta / Global",
    "quotePrefix": "We turn ambitious ideas into",
    "quoteHighlight": "impactful digital stories",
    "quoteSuffix": "that help brands pop up and stay remembered.",
    "bioPrimary": "With over 7 years of hands-on experience across branding, social media direction, and digital campaigns, our founder built Lumi to bridge expressive design with real commercial growth.",
    "bioSecondary": "Having partnered with emerging local favorites and international brands across fintech, luxury fashion, and F&B, he leads every project with sharp visual intuition and collaborative clarity.",
    "credentials": [
      {
        "title": "Google Indonesia",
        "subtitle": "Google For Your Business",
        "issuedAt": "Issued Oct 2019"
      },
      {
        "title": "Indonesian Ministry of Communication and Digital Affairs",
        "subtitle": "Informatics Change Agent",
        "issuedAt": "Issued April 2016"
      },
      {
        "title": "Indonesian Professional Certification Authority",
        "subtitle": "Media Relation Officer",
        "issuedAt": "Issued Oct 2021"
      }
    ]
  }
}
```

**Response `200 OK`:**

```json
{
  "key": "founder_profile",
  "value": {
    "name": "Milzam Ghazian Alhazmi",
    "role": "Founder & Creative Director",
    "location": "Jakarta / Global",
    "photoUrl": "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=1200&q=80",
    "quotePrefix": "We turn ambitious ideas into",
    "quoteHighlight": "impactful digital stories",
    "quoteSuffix": "that help brands pop up and stay remembered.",
    "bioPrimary": "With over 7 years of hands-on experience across branding, social media direction, and digital campaigns, our founder built Lumi to bridge expressive design with real commercial growth.",
    "bioSecondary": "Having partnered with emerging local favorites and international brands across fintech, luxury fashion, and F&B, he leads every project with sharp visual intuition and collaborative clarity.",
    "credentials": [
      {
        "title": "Google Indonesia",
        "subtitle": "Google For Your Business",
        "issuedAt": "Issued Oct 2019",
        "logoUrl": "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?auto=format&fit=crop&w=400&h=400&q=80"
      },
      {
        "title": "Indonesian Ministry of Communication and Digital Affairs",
        "subtitle": "Informatics Change Agent",
        "issuedAt": "Issued April 2016",
        "logoUrl": "https://images.unsplash.com/photo-1550684848-fac1c5b4e853?auto=format&fit=crop&w=400&h=400&q=80"
      },
      {
        "title": "Indonesian Professional Certification Authority",
        "subtitle": "Media Relation Officer",
        "issuedAt": "Issued Oct 2021",
        "logoUrl": "https://images.unsplash.com/photo-1579783902614-a3fb3927b6a5?auto=format&fit=crop&w=400&h=400&q=80"
      }
    ]
  },
  "updated_at": "2026-12-13T17:10:00Z"
}
```

#### `POST /api/v1/admin/landing/founder/credentials/0/logo`

Direct upload logo credential berdasarkan index (`0`, `1`, `2`, ...) langsung ke `storage.Storage`.

**Request (`multipart/form-data`):**

- `file`: Logo credential (PNG/WEBP/JPG/GIF)

**Response `200 OK`:**

```json
{
  "index": 0,
  "logoUrl": "https://media.lumistd.com/landing/credential-0-01JFG0.webp"
}
```

#### `DELETE /api/v1/admin/landing/founder/credentials/0/logo`

**Response `200 OK`:**

```json
{
  "message": "credential logo deleted successfully"
}
```

#### `PUT /api/v1/admin/landing/sections/services_section`

Contoh update section 1-to-1 beserta nested `cards[]`:

**Request Body:**

```json
{
  "value": {
    "eyebrow": "Our Services",
    "title": "Creative & Digital Solutions",
    "subtitle": "Thoughtful design, social direction, and campaigns crafted to help brands stand out.",
    "cards": [
      {
        "key": "social-media-management",
        "title": "Social Media Management",
        "description": "End-to-end Instagram, TikTok, and social channel direction—from monthly content pillars and copywriting to cohesive feed curation."
      }
    ]
  }
}
```

**Response `200 OK`:**

```json
{
  "key": "services_section",
  "value": {
    "eyebrow": "Our Services",
    "title": "Creative & Digital Solutions",
    "subtitle": "Thoughtful design, social direction, and campaigns crafted to help brands stand out.",
    "cards": [
      {
        "key": "social-media-management",
        "title": "Social Media Management",
        "description": "End-to-end Instagram, TikTok, and social channel direction—from monthly content pillars and copywriting to cohesive feed curation.",
        "imageUrl": "https://media.lumistd.com/landing/service-social-media-management-01JFG0.webp"
      }
    ]
  },
  "updated_at": "2026-12-13T17:10:00Z"
}
```

#### `POST /api/v1/admin/landing/services/cards/{key}/image`

Direct upload gambar cover item `services_section.cards[]` berdasarkan `key` langsung ke `storage.Storage`.

**Request (`multipart/form-data`):**

- `file`: Gambar cover service (JPG/PNG/WEBP)

**Response `200 OK`:**

```json
{
  "key": "social-media-management",
  "imageUrl": "https://media.lumistd.com/landing/service-social-media-management-01JFG0.webp"
}
```

#### `DELETE /api/v1/admin/landing/services/cards/{key}/image`

Menghapus gambar cover item `services_section.cards[]` pada `key` terkait dari `storage.Storage` dan mengosongkan `imageUrl`.

**Response `200 OK`:**

```json
{
  "message": "service card image deleted successfully"
}
```

#### `POST /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo`

Direct upload logo brand pada `clients_section.groups[]` berdasarkan `groupKey` dan `brandKey` langsung ke `storage.Storage`.

**Request (`multipart/form-data`):**

- `file`: Logo client (PNG/WEBP/SVG/JPG)

**Response `200 OK`:**

```json
{
  "groupKey": "food-beverage",
  "brandKey": "kopi-nala",
  "logoUrl": "https://media.lumistd.com/landing/client-kopi-nala-01JFG0.webp"
}
```

#### `DELETE /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo`

Menghapus logo brand pada `clients_section.groups[]` dari `storage.Storage` dan mengosongkan `logoUrl`.

**Response `200 OK`:**

```json
{
  "message": "client brand logo deleted successfully"
}
```

#### `POST /api/v1/admin/landing/deck/file`

Direct upload file PDF Private Portfolio Deck langsung ke `storage.Storage`. Field `deckFileUrl` bersifat privat (hanya tampil di Admin CMS & dikirim via email saat visitor submit form `POST /api/v1/deck-requests`, tidak diekspos di `GET /api/v1/landing`).

**Request (`multipart/form-data`):**

- `file`: File PDF Portfolio Deck (`.pdf`)

**Response `200 OK`:**

```json
{
  "deckFileUrl": "https://media.lumistd.com/landing/studio-deck-2026-01JFG0.pdf"
}
```

#### `DELETE /api/v1/admin/landing/deck/file`

Menghapus file PDF Portfolio Deck dari `storage.Storage` dan mengosongkan `deckFileUrl`.

**Response `200 OK`:**

```json
{
  "message": "deck file deleted successfully"
}
```

---

### 2.2. Projects (`projects.read` / `projects.create` / `projects.update` / `projects.delete`)

#### `POST /api/v1/admin/projects`

**Request Body:**

```json
{
  "slug": "legacy-funded-markets",
  "name": "LEGACY FUNDED MARKETS",
  "tagline": "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
  "category": "Social Media Design / Fintech & Prop Trading",
  "year": "2026",
  "summary": "Legacy Funded Markets is a modern proprietary trading firm empowering forex, gold, and indices traders worldwide. We crafted a sharp, high-contrast dark emerald and gold visual identity tailored for active trading communities.",
  "challenge": "The prop-trading and fintech space is saturated with generic templates that struggle to build credibility. Legacy Funded Markets needed authoritative, high-impact visuals that stood out instantly in traders’ feeds.",
  "solution": "We developed a bold visual system combining deep emerald lighting, metallic gold accents, clear payout & challenge breakdowns, and cinematic trader spotlights across Instagram feeds and ad creatives.",
  "deliverables": [
    "Social Media Art Direction",
    "Instagram Feed System",
    "Promotional Key Visuals",
    "Ad Creatives",
    "Trader Spotlight Templates"
  ],
  "metrics": [
    { "label": "Engagement Lift", "value": "+148%" },
    { "label": "Assets Delivered", "value": "120+" },
    { "label": "Ad CTR Boost", "value": "2.6x" }
  ],
  "bannerMediaId": "01M9RAQESYX8DC4PDJEH6DGRYQ",
  "mobileBannerMediaId": "01M9RARZ2TETM76TTBY4PEX7GZ",
  "isFeatured": true,
  "status": "published",
  "sortOrder": 1
}
```

**Response `201 Created`:**

```json
{
  "id": "01JFG0PROJECT0000000000001",
  "slug": "legacy-funded-markets",
  "name": "LEGACY FUNDED MARKETS",
  "tagline": "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
  "category": "Social Media Design / Fintech & Prop Trading",
  "year": "2026",
  "summary": "Legacy Funded Markets is a modern proprietary trading firm empowering forex, gold, and indices traders worldwide. We crafted a sharp, high-contrast dark emerald and gold visual identity tailored for active trading communities.",
  "challenge": "The prop-trading and fintech space is saturated with generic templates that struggle to build credibility. Legacy Funded Markets needed authoritative, high-impact visuals that stood out instantly in traders’ feeds.",
  "solution": "We developed a bold visual system combining deep emerald lighting, metallic gold accents, clear payout & challenge breakdowns, and cinematic trader spotlights across Instagram feeds and ad creatives.",
  "deliverables": [
    "Social Media Art Direction",
    "Instagram Feed System",
    "Promotional Key Visuals",
    "Ad Creatives",
    "Trader Spotlight Templates"
  ],
  "metrics": [
    { "label": "Engagement Lift", "value": "+148%" },
    { "label": "Assets Delivered", "value": "120+" },
    { "label": "Ad CTR Boost", "value": "2.6x" }
  ],
  "bannerMediaId": "01M9RAQESYX8DC4PDJEH6DGRYQ",
  "bannerUrl": "https://media.lumistd.com/01M9RAQESYX8DC4PDJEH6DGRYQ.webp",
  "mobileBannerMediaId": "01M9RARZ2TETM76TTBY4PEX7GZ",
  "mobileBannerUrl": "https://media.lumistd.com/01M9RARZ2TETM76TTBY4PEX7GZ.webp",
  "isFeatured": true,
  "status": "published",
  "sortOrder": 1,
  "createdAt": "2026-12-13T17:00:00Z",
  "updatedAt": "2026-12-13T17:00:00Z"
}
```

#### `DELETE /api/v1/admin/projects/01JFG0PROJECT0000000000001`

**Response `200 OK`:**

```json
{
  "message": "project deleted successfully"
}
```

---

### 2.3. Deck Requests / Leads (`landing.read`)

#### `GET /api/v1/admin/deck-requests?page=1&limit=10`

Daftar visitor yang mengajukan permintaan Private Portfolio Deck melalui form `"Request Full Deck"`.

**Response `200 OK`:**

```json
{
  "data": [
    {
      "id": "01JFG0DECKREQ0000000000001",
      "name": "Nadia Kusuma",
      "email": "nadia@company.com",
      "company": "Brand Indonesia",
      "timeline": "1 – 2 Months",
      "emailStatus": "sent",
      "createdAt": "2026-12-17T00:30:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total_items": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

---

## 3. Contoh Error Responses (Standar `utils.ErrorResponse`)

### `400 Bad Request` (`VALIDATION_FAILED`)

```json
{
  "code": "VALIDATION_FAILED",
  "error": "validation failed",
  "message": "validation failed",
  "errors": {
    "bannerMediaId": {
      "code": "INVALID_ULID",
      "message": "bannerMediaId must be a valid 26-character ULID"
    },
    "status": {
      "code": "INVALID_ENUM",
      "message": "status must be one of: draft, published, archived"
    }
  }
}
```

### `404 Not Found` (`NOT_FOUND`)

```json
{
  "code": "PROJECT_NOT_FOUND",
  "error": "project not found",
  "message": "project not found"
}
```

### `409 Conflict` (`CONFLICT` — Duplicate Slug)

```json
{
  "code": "DUPLICATE_SLUG",
  "error": "project with this slug already exists",
  "message": "project with this slug already exists"
}
```
